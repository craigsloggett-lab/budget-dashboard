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
	ErrEmptyCategory = errors.New("category name is empty")
	ErrInvalidMonth  = errors.New("month must be in the form 2006-01")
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

type Category struct {
	name string
}

func ParseCategory(s string) (Category, error) {
	name := strings.TrimSpace(s)
	if name == "" {
		return Category{}, ErrEmptyCategory
	}

	return Category{name: name}, nil
}

func (c Category) String() string { return c.name }

func (c Category) IsZero() bool { return c.name == "" }

type Month struct {
	year  int
	month time.Month
}

func ParseMonth(s string) (Month, error) {
	t, err := time.Parse("2006-01", s)
	if err != nil {
		return Month{}, fmt.Errorf("%w: %q", ErrInvalidMonth, s)
	}

	return MonthOf(t), nil
}

// MonthOf uses t's own time zone, without converting it.
func MonthOf(t time.Time) Month {
	return Month{year: t.Year(), month: t.Month()}
}

func (m Month) AddMonths(n int) Month {
	return MonthOf(time.Date(m.year, m.month+time.Month(n), 1, 0, 0, 0, 0, time.UTC))
}

func (m Month) String() string {
	return fmt.Sprintf("%04d-%02d", m.year, int(m.month))
}

func (m Month) IsZero() bool { return m == Month{} }

// Contains uses t's own time zone, without converting it.
func (m Month) Contains(t time.Time) bool {
	return t.Year() == m.year && t.Month() == m.month
}

type Transaction struct {
	Date        time.Time
	Description string
	Category    Category
	Amount      Cents
}

type Summary struct {
	Income   Cents
	Spending Cents
	Net      Cents
}

type CategoryTotal struct {
	Category Category
	Spent    Cents
}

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
