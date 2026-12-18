package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/craigsloggett-lab/budget-dashboard/internal/bank"
	"github.com/craigsloggett-lab/budget-dashboard/internal/budget"
	"github.com/craigsloggett-lab/budget-dashboard/internal/dashboard"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("budget-dashboard", flag.ContinueOnError)
	addr := flags.String("addr", "localhost:8080", "address to listen on")
	month := budget.MonthOf(time.Now())
	flags.Func("month", "default month to show, in the form 2006-01 (default the current month)", func(s string) error {
		parsed, err := budget.ParseMonth(s)
		if err != nil {
			return fmt.Errorf("parse month: %w", err)
		}
		month = parsed

		return nil
	})

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}

		return fmt.Errorf("parse flags: %w", err)
	}

	txs, err := bank.Transactions()
	if err != nil {
		return fmt.Errorf("load transactions: %w", err)
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           dashboard.NewHandler(txs, month),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("serving the dashboard for %s at http://%s", month, *addr)

	if err := srv.ListenAndServe(); err != nil {
		return fmt.Errorf("serve: %w", err)
	}

	return nil
}
