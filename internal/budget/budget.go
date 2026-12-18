// Package budget computes monthly totals from transactions.
package budget

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

var (
	// ErrEmptyCategory is returned by ParseCategory.
	ErrEmptyCategory = errors.New("category name is empty")
	// ErrInvalidMonth is returned by ParseMonth.
	ErrInvalidMonth = errors.New("month must be in the form 2006-01")
)

// Cents is positive for income and negative for spending.
type Cents int64

func (c Cents) String() string {
	sign := ""
	abs := uint64(c)
	if c < 0 {
		sign = "-"
		abs = -abs
	}

	return fmt.Sprintf("%s$%d.%02d", sign, abs/100, abs%100)
}

// Category is a spending category.
type Category struct {
	name string
}

// ParseCategory trims surrounding space.
func ParseCategory(s string) (Category, error) {
	name := strings.TrimSpace(s)
	if name == "" {
		return Category{}, ErrEmptyCategory
	}

	return Category{name: name}, nil
}

func (c Category) String() string { return c.name }

// IsZero reports whether c is unset.
func (c Category) IsZero() bool { return c.name == "" }

// Month is a calendar month.
type Month struct {
	year  int
	month time.Month
}

// ParseMonth accepts YYYY-MM.
func ParseMonth(s string) (Month, error) {
	t, err := time.Parse("2006-01", s)
	if err != nil {
		return Month{}, fmt.Errorf("%w: %q", ErrInvalidMonth, s)
	}

	return Month{year: t.Year(), month: t.Month()}, nil
}

func (m Month) String() string {
	return fmt.Sprintf("%04d-%02d", m.year, int(m.month))
}

// IsZero reports whether m is unset.
func (m Month) IsZero() bool { return m == Month{} }

// Contains uses t's own time zone, without converting it.
func (m Month) Contains(t time.Time) bool {
	return t.Year() == m.year && t.Month() == m.month
}

// Transaction is one dated movement of money.
type Transaction struct {
	Date        time.Time
	Description string
	Category    Category
	Amount      Cents
}

// Summary reports Spending as a positive amount.
type Summary struct {
	Income   Cents
	Spending Cents
	Net      Cents
}

// CategoryTotal reports Spent as a positive amount.
type CategoryTotal struct {
	Category Category
	Spent    Cents
}

// Summarize totals the transactions in month.
func Summarize(txs []Transaction, month Month) Summary {
	var sum Summary

	for _, trans := range txs {
		if !month.Contains(trans.Date) {
			continue
		}

		if trans.Amount > 0 {
			sum.Income += trans.Amount
		} else {
			sum.Spending -= trans.Amount
		}
	}
	sum.Net = sum.Income - sum.Spending

	return sum
}

// SpendingByCategory totals spending per category in month.
func SpendingByCategory(txs []Transaction, month Month) []CategoryTotal {
	spent := make(map[Category]Cents)
	for _, trans := range txs {
		if trans.Amount < 0 && month.Contains(trans.Date) {
			spent[trans.Category] -= trans.Amount
		}
	}

	var totals []CategoryTotal
	for cat, amount := range spent {
		totals = append(totals, CategoryTotal{Category: cat, Spent: amount})
	}

	slices.SortFunc(totals, func(a, b CategoryTotal) int {
		return cmp.Or(
			cmp.Compare(b.Spent, a.Spent),
			cmp.Compare(a.Category.String(), b.Category.String()),
		)
	})

	return totals
}
