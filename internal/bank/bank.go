package bank

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/craigsloggett-lab/budget-dashboard/internal/budget"
)

var (
	ErrInvalidDate      = errors.New("date must be in the form 2006-01-02")
	ErrEmptyDescription = errors.New("description is empty")
	ErrZeroAmount       = errors.New("amount is zero")
)

//go:embed transactions.json
var fixture []byte

type row struct {
	Date        string `json:"date"`
	Description string `json:"description"`
	Category    string `json:"category"`
	AmountCents int64  `json:"amount_cents"`
}

func Transactions() ([]budget.Transaction, error) {
	return Parse(bytes.NewReader(fixture))
}

func Parse(r io.Reader) ([]budget.Transaction, error) {
	var rows []row
	if err := json.NewDecoder(r).Decode(&rows); err != nil {
		return nil, fmt.Errorf("decode transactions: %w", err)
	}

	txs := make([]budget.Transaction, 0, len(rows))
	for i, raw := range rows {
		trans, err := raw.transaction()
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", i, err)
		}

		txs = append(txs, trans)
	}

	return txs, nil
}

func (raw row) transaction() (budget.Transaction, error) {
	date, err := time.Parse(time.DateOnly, raw.Date)
	if err != nil {
		return budget.Transaction{}, fmt.Errorf("%w: %q", ErrInvalidDate, raw.Date)
	}

	cat, err := budget.ParseCategory(raw.Category)
	if err != nil {
		return budget.Transaction{}, fmt.Errorf("parse category: %w", err)
	}

	if strings.TrimSpace(raw.Description) == "" {
		return budget.Transaction{}, ErrEmptyDescription
	}

	if raw.AmountCents == 0 {
		return budget.Transaction{}, ErrZeroAmount
	}

	return budget.Transaction{
		Date:        date,
		Description: raw.Description,
		Category:    cat,
		Amount:      budget.Cents(raw.AmountCents),
	}, nil
}
