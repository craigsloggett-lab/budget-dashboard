package budget_test

import (
	"slices"
	"testing"
	"time"

	"github.com/craigsloggett-lab/budget-dashboard/internal/budget"
)

func mustMonth(t *testing.T, s string) budget.Month {
	t.Helper()

	m, err := budget.ParseMonth(s)
	if err != nil {
		t.Fatalf("ParseMonth(%q): %v", s, err)
	}

	return m
}

func mustCategory(t *testing.T, s string) budget.Category {
	t.Helper()

	c, err := budget.ParseCategory(s)
	if err != nil {
		t.Fatalf("ParseCategory(%q): %v", s, err)
	}

	return c
}

func date(y int, m time.Month, d, hour, minute, sec, ns int) time.Time {
	return time.Date(y, m, d, hour, minute, sec, ns, time.UTC)
}

func TestCentsString(t *testing.T) {
	tests := []struct {
		name string
		in   budget.Cents
		want string
	}{
		{"positive", 123456, "$1234.56"},
		{"negative", -1205, "-$12.05"},
		{"zero", 0, "$0.00"},
		{"under one dollar", 7, "$0.07"},
		{"negative under one dollar", -50, "-$0.50"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.in.String(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseMonth(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{"valid", "2026-11", "2026-11", false},
		{"valid january", "2026-01", "2026-01", false},
		{"empty", "", "", true},
		{"month out of range", "2026-13", "", true},
		{"month zero", "2026-00", "", true},
		{"single digit month", "2026-1", "", true},
		{"with day", "2026-11-05", "", true},
		{"wrong separator", "2026/11", "", true},
		{"surrounding space", " 2026-11", "", true},
		{"text", "november", "", true},
	}
	for _, tcase := range tests {
		t.Run(tcase.name, func(t *testing.T) {
			got, err := budget.ParseMonth(tcase.in)
			if (err != nil) != tcase.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tcase.wantErr)
			}
			if err == nil && got.String() != tcase.want {
				t.Errorf("got %q, want %q", got, tcase.want)
			}
			if err != nil && !got.IsZero() {
				t.Errorf("got non-zero month %q on error", got)
			}
		})
	}
}

func TestMonthContains(t *testing.T) {
	month := mustMonth(t, "2026-11")
	est := time.FixedZone("EST", -5*60*60)

	tests := []struct {
		name string
		in   time.Time
		want bool
	}{
		{"first instant", date(2026, 11, 1, 0, 0, 0, 0), true},
		{"last instant", date(2026, 11, 30, 23, 59, 59, 999999999), true},
		{"just before", date(2026, 10, 31, 23, 59, 59, 999999999), false},
		{"just after", date(2026, 12, 1, 0, 0, 0, 0), false},
		{"same month other year", date(2025, 11, 15, 0, 0, 0, 0), false},
		{"judged by own zone", time.Date(2026, 11, 30, 23, 0, 0, 0, est), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := month.Contains(tt.in); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMonthAddMonths(t *testing.T) {
	tests := []struct {
		name string
		in   string
		n    int
		want string
	}{
		{"next across year", "2026-12", 1, "2027-01"},
		{"previous across year", "2026-01", -1, "2025-12"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mustMonth(t, tt.in).AddMonths(tt.n); got.String() != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseCategory(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{"valid", "Groceries", "Groceries", false},
		{"trims space", "  Rent\t", "Rent", false},
		{"empty", "", "", true},
		{"only space", "   ", "", true},
	}
	for _, tcase := range tests {
		t.Run(tcase.name, func(t *testing.T) {
			got, err := budget.ParseCategory(tcase.in)
			if (err != nil) != tcase.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tcase.wantErr)
			}
			if got.String() != tcase.want {
				t.Errorf("got %q, want %q", got, tcase.want)
			}
			if got.IsZero() != tcase.wantErr {
				t.Errorf("IsZero = %v, want %v", got.IsZero(), tcase.wantErr)
			}
		})
	}
}

func TestSummarize(t *testing.T) {
	month := mustMonth(t, "2026-11")
	food := mustCategory(t, "Groceries")
	pay := mustCategory(t, "Salary")

	tests := []struct {
		name string
		txs  []budget.Transaction
		want budget.Summary
	}{
		{"no transactions", nil, budget.Summary{}},
		{
			"only income",
			[]budget.Transaction{{Date: date(2026, 11, 5, 9, 0, 0, 0), Category: pay, Amount: 300000}},
			budget.Summary{Income: 300000, Net: 300000},
		},
		{
			"only spending",
			[]budget.Transaction{
				{Date: date(2026, 11, 5, 9, 0, 0, 0), Category: food, Amount: -2500},
				{Date: date(2026, 11, 6, 9, 0, 0, 0), Category: food, Amount: -1500},
			},
			budget.Summary{Spending: 4000, Net: -4000},
		},
		{
			"month boundaries",
			[]budget.Transaction{
				{Date: date(2026, 10, 31, 23, 59, 59, 999999999), Category: food, Amount: -100},
				{Date: date(2026, 11, 1, 0, 0, 0, 0), Category: food, Amount: -200},
				{Date: date(2026, 11, 30, 23, 59, 59, 999999999), Category: pay, Amount: 1000},
				{Date: date(2026, 12, 1, 0, 0, 0, 0), Category: pay, Amount: 5000},
			},
			budget.Summary{Income: 1000, Spending: 200, Net: 800},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := budget.Summarize(tt.txs, month); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestSpendingByCategory(t *testing.T) {
	month := mustMonth(t, "2026-11")
	food := mustCategory(t, "Groceries")
	rent := mustCategory(t, "Rent")
	fun := mustCategory(t, "Fun")
	pay := mustCategory(t, "Salary")
	day := date(2026, 11, 10, 12, 0, 0, 0)

	tests := []struct {
		name string
		txs  []budget.Transaction
		want []budget.CategoryTotal
	}{
		{"no transactions", nil, nil},
		{
			"only income",
			[]budget.Transaction{{Date: day, Category: pay, Amount: 1000}},
			nil,
		},
		{
			"sorted by spent then name",
			[]budget.Transaction{
				{Date: day, Category: rent, Amount: -500},
				{Date: day, Category: food, Amount: -300},
				{Date: day, Category: fun, Amount: -300},
				{Date: day, Category: food, Amount: -700},
				{Date: day, Category: pay, Amount: 9000},
			},
			[]budget.CategoryTotal{
				{Category: food, Spent: 1000},
				{Category: rent, Spent: 500},
				{Category: fun, Spent: 300},
			},
		},
		{
			"ties broken by name",
			[]budget.Transaction{
				{Date: day, Category: rent, Amount: -300},
				{Date: day, Category: fun, Amount: -300},
				{Date: day, Category: food, Amount: -300},
			},
			[]budget.CategoryTotal{
				{Category: fun, Spent: 300},
				{Category: food, Spent: 300},
				{Category: rent, Spent: 300},
			},
		},
		{
			"month boundaries",
			[]budget.Transaction{
				{Date: date(2026, 10, 31, 23, 59, 59, 999999999), Category: rent, Amount: -100},
				{Date: date(2026, 11, 1, 0, 0, 0, 0), Category: food, Amount: -200},
				{Date: date(2026, 11, 30, 23, 59, 59, 999999999), Category: food, Amount: -300},
				{Date: date(2026, 12, 1, 0, 0, 0, 0), Category: rent, Amount: -400},
			},
			[]budget.CategoryTotal{{Category: food, Spent: 500}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := budget.SpendingByCategory(tt.txs, month)
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
