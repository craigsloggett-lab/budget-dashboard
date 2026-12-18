// Package budget holds the domain types and the monthly totals behind the dashboard.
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
	// ErrEmptyCategory is returned by ParseCategory for a blank name.
	ErrEmptyCategory = errors.New("category name is empty")
	// ErrInvalidMonth is returned by ParseMonth for input that is not a YYYY-MM month.
	ErrInvalidMonth = errors.New("month must be in the form 2006-01")
)

// Cents is an amount of money in cents. Income is positive and spending is negative.
type Cents int64

// String formats c as dollars with two decimals and a leading minus sign when negative.
func (c Cents) String() string {
	sign := ""
	abs := uint64(c)
	if c < 0 {
		sign = "-"
		abs = -abs
	}

	return fmt.Sprintf("%s$%d.%02d", sign, abs/100, abs%100)
}

// Category is a spending category such as Groceries. Build one with ParseCategory.
type Category struct {
	name string
}

// ParseCategory trims surrounding space and rejects an empty name.
func ParseCategory(s string) (Category, error) {
	name := strings.TrimSpace(s)
	if name == "" {
		return Category{}, ErrEmptyCategory
	}

	return Category{name: name}, nil
}

// String returns the category name.
func (c Category) String() string { return c.name }

// IsZero reports whether c is the zero Category.
func (c Category) IsZero() bool { return c.name == "" }

// Month is a calendar month. Build one with ParseMonth.
type Month struct {
	year  int
	month time.Month
}

// ParseMonth accepts only the form 2026-11.
func ParseMonth(s string) (Month, error) {
	t, err := time.Parse("2006-01", s)
	if err != nil {
		return Month{}, fmt.Errorf("%w: %q", ErrInvalidMonth, s)
	}

	return Month{year: t.Year(), month: t.Month()}, nil
}

// String returns the form ParseMonth accepts.
func (m Month) String() string {
	return fmt.Sprintf("%04d-%02d", m.year, int(m.month))
}

// IsZero reports whether m is the zero Month.
func (m Month) IsZero() bool { return m == Month{} }

// Contains judges t by its own year and month, without converting its time zone.
func (m Month) Contains(t time.Time) bool {
	return t.Year() == m.year && t.Month() == m.month
}

// Transaction is one dated movement of money. Income is positive and spending is negative.
type Transaction struct {
	Date        time.Time
	Description string
	Category    Category
	Amount      Cents
}

// Summary totals one month. Spending is a positive number.
type Summary struct {
	Income   Cents
	Spending Cents
	Net      Cents
}

// CategoryTotal is the positive amount spent in one category.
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

// Largest returns the spending transaction in month with the most negative amount.
// It reports false when the month has no spending. The earliest such transaction
// in txs wins a tie.
func Largest(txs []Transaction, month Month) (Transaction, bool) {
	var largest Transaction
	var found bool

	for _, trans := range txs {
		if trans.Amount >= 0 || !month.Contains(trans.Date) {
			continue
		}

		if !found || trans.Amount < largest.Amount {
			largest = trans
			found = true
		}
	}

	return largest, found
}

// SpendingByCategory totals spending per category in month, largest first, then by name.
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
