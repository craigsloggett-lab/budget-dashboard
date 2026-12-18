package dashboard

import (
	"bytes"
	"embed"
	"html/template"
	"log"
	"net/http"
	"slices"

	"github.com/craigsloggett-lab/budget-dashboard/internal/budget"
)

//go:embed page.html
var files embed.FS

type page struct {
	Month        budget.Month
	Previous     budget.Month
	Next         budget.Month
	Summary      budget.Summary
	Categories   []budget.CategoryTotal
	Transactions []budget.Transaction
}

type handler struct {
	txs          []budget.Transaction
	defaultMonth budget.Month
	tmpl         *template.Template
}

func NewHandler(txs []budget.Transaction, defaultMonth budget.Month) http.Handler {
	dash := &handler{
		txs:          txs,
		defaultMonth: defaultMonth,
		tmpl:         template.Must(template.ParseFS(files, "page.html")),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", dash.dashboard)
	mux.HandleFunc("GET /healthz", healthz)

	return mux
}

func healthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok"))
}

func (h *handler) dashboard(w http.ResponseWriter, r *http.Request) {
	month := h.defaultMonth
	if raw := r.URL.Query().Get("month"); raw != "" {
		parsed, err := budget.ParseMonth(raw)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)

			return
		}

		month = parsed
	}

	// Render into a buffer so a template error can still become a 500.
	var buf bytes.Buffer
	if err := h.tmpl.Execute(&buf, h.page(month)); err != nil {
		log.Printf("render dashboard for %s: %v", month, err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = buf.WriteTo(w)
}

func (h *handler) page(month budget.Month) page {
	var txs []budget.Transaction
	for _, trans := range h.txs {
		if month.Contains(trans.Date) {
			txs = append(txs, trans)
		}
	}

	slices.SortStableFunc(txs, func(a, b budget.Transaction) int {
		return b.Date.Compare(a.Date)
	})

	return page{
		Month:        month,
		Previous:     month.AddMonths(-1),
		Next:         month.AddMonths(1),
		Summary:      budget.Summarize(h.txs, month),
		Categories:   budget.SpendingByCategory(h.txs, month),
		Transactions: txs,
	}
}
