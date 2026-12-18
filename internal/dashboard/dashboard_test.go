package dashboard_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/craigsloggett-lab/budget-dashboard/internal/budget"
	"github.com/craigsloggett-lab/budget-dashboard/internal/dashboard"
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

func day(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func newHandler(t *testing.T) http.Handler {
	t.Helper()

	pay := mustCategory(t, "Salary")
	rent := mustCategory(t, "Rent")
	food := mustCategory(t, "Groceries")
	txs := []budget.Transaction{
		{Date: day(2026, 10, 1), Description: "October pay", Category: pay, Amount: 200000},
		{Date: day(2026, 10, 2), Description: "October rent", Category: rent, Amount: -150000},
		{Date: day(2026, 11, 1), Description: "November pay", Category: pay, Amount: 300000},
		{Date: day(2026, 11, 3), Description: "FreshMart", Category: food, Amount: -4250},
	}

	return dashboard.NewHandler(txs, mustMonth(t, "2026-11"))
}

func income(c budget.Cents) string   { return "<dt>Income</dt><dd>" + c.String() + "</dd>" }
func spending(c budget.Cents) string { return "<dt>Spending</dt><dd>" + c.String() + "</dd>" }
func net(c budget.Cents) string      { return "<dt>Net</dt><dd>" + c.String() + "</dd>" }

func TestHandler(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		target     string
		wantStatus int
		wantBody   []string
	}{
		{
			"default month",
			http.MethodGet, "/", http.StatusOK,
			[]string{
				"<h1>2026-11</h1>", "?month=2026-10", "?month=2026-12",
				income(300000), spending(4250), net(295750),
				"<td>2026-11-03</td><td>FreshMart</td><td>Groceries</td><td class=\"amount\">-$42.50</td>",
			},
		},
		{
			"month with no transactions",
			http.MethodGet, "/?month=2027-01", http.StatusOK,
			[]string{income(0), spending(0), net(0), "No spending this month.", "No transactions this month."},
		},
		{"invalid month", http.MethodGet, "/?month=2026-13", http.StatusBadRequest, nil},
		{"healthz", http.MethodGet, "/healthz", http.StatusOK, []string{"ok"}},
		{"unknown path", http.MethodGet, "/missing", http.StatusNotFound, nil},
		{"post to root", http.MethodPost, "/", http.StatusMethodNotAllowed, nil},
	}
	for _, tcase := range tests {
		t.Run(tcase.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			newHandler(t).ServeHTTP(rec, httptest.NewRequest(tcase.method, tcase.target, nil))

			if rec.Code != tcase.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tcase.wantStatus)
			}

			body := rec.Body.String()
			for _, want := range tcase.wantBody {
				if !strings.Contains(body, want) {
					t.Errorf("body does not contain %q:\n%s", want, body)
				}
			}
		})
	}
}

func TestHandlerListsNewestFirst(t *testing.T) {
	tests := []struct {
		name   string
		target string
		order  []string
	}{
		{"november", "/", []string{"FreshMart", "November pay"}},
	}
	for _, tcase := range tests {
		t.Run(tcase.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			newHandler(t).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tcase.target, nil))

			body := rec.Body.String()
			last := -1
			for _, desc := range tcase.order {
				at := strings.Index(body, "<td>"+desc+"</td>")
				if at <= last {
					t.Fatalf("%q is out of order in:\n%s", desc, body)
				}
				last = at
			}
		})
	}
}
