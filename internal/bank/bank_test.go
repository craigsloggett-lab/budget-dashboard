package bank_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/craigsloggett-lab/budget-dashboard/internal/bank"
	"github.com/craigsloggett-lab/budget-dashboard/internal/budget"
)

const validRow = `{"date": "2026-11-01", "description": "Payroll", "category": "Salary", "amount_cents": 420000}`

func TestParse(t *testing.T) {
	salary, err := budget.ParseCategory("Salary")
	if err != nil {
		t.Fatal(err)
	}

	groceries, err := budget.ParseCategory("Groceries")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		in   string
		want []budget.Transaction
	}{
		{
			"income and spending",
			`[` + validRow + `,
			  {"date": "2026-11-03", "description": "FreshMart", "category": "Groceries", "amount_cents": -8743}]`,
			[]budget.Transaction{
				{Date: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), Description: "Payroll", Category: salary, Amount: 420000},
				{Date: time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC), Description: "FreshMart", Category: groceries, Amount: -8743},
			},
		},
	}
	for _, tcase := range tests {
		t.Run(tcase.name, func(t *testing.T) {
			got, err := bank.Parse(strings.NewReader(tcase.in))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !slices.Equal(got, tcase.want) {
				t.Errorf("got %+v, want %+v", got, tcase.want)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name    string
		badRow  string
		wantIs  error
		wantMsg string
	}{
		{"malformed document", `{"date": `, nil, "decode transactions"},
		{
			"bad date",
			`{"date": "2026-11-31", "description": "FreshMart", "category": "Groceries", "amount_cents": -100}`,
			bank.ErrInvalidDate, "row 1",
		},
		{
			"empty category",
			`{"date": "2026-11-03", "description": "FreshMart", "category": "", "amount_cents": -100}`,
			budget.ErrEmptyCategory, "row 1",
		},
		{
			"empty description",
			`{"date": "2026-11-03", "description": " ", "category": "Groceries", "amount_cents": -100}`,
			bank.ErrEmptyDescription, "row 1",
		},
		{
			"zero amount",
			`{"date": "2026-11-03", "description": "FreshMart", "category": "Groceries", "amount_cents": 0}`,
			bank.ErrZeroAmount, "row 1",
		},
	}
	for _, tcase := range tests {
		t.Run(tcase.name, func(t *testing.T) {
			got, err := bank.Parse(strings.NewReader(`[` + validRow + `,` + tcase.badRow + `]`))
			if err == nil {
				t.Fatalf("got %+v, want error", got)
			}

			if tcase.wantIs != nil && !errors.Is(err, tcase.wantIs) {
				t.Errorf("err = %v, want %v", err, tcase.wantIs)
			}

			if !strings.Contains(err.Error(), tcase.wantMsg) {
				t.Errorf("err = %q, want it to contain %q", err, tcase.wantMsg)
			}

			if got != nil {
				t.Errorf("got %+v, want nil", got)
			}
		})
	}
}

func TestTransactions(t *testing.T) {
	txs, err := bank.Transactions()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tests := []struct {
		name  string
		month string
	}{
		{"has october", "2026-10"},
		{"has november", "2026-11"},
		{"has december", "2026-12"},
	}
	for _, tcase := range tests {
		t.Run(tcase.name, func(t *testing.T) {
			month, err := budget.ParseMonth(tcase.month)
			if err != nil {
				t.Fatal(err)
			}

			if !slices.ContainsFunc(txs, func(trans budget.Transaction) bool { return month.Contains(trans.Date) }) {
				t.Errorf("no transactions in %s", month)
			}
		})
	}
}
