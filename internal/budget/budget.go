// Package budget totals transactions for the dashboard.
package budget

import "time"

// Transaction is one entry from the bank provider.
type Transaction struct {
	Date        time.Time
	AmountCents int64
	Category    string
}

// TotalInRange returns the sum, in cents, of every transaction dated from
// start to end, inclusive.
func TotalInRange(txs []Transaction, start, end time.Time) int64 {
	var total int64

	for _, tx := range txs {
		if tx.Date.Before(start) || tx.Date.After(end) {
			continue
		}

		total += tx.AmountCents
	}

	return total
}

// Largest returns the transaction with the greatest AmountCents. It reports
// false when txs is empty. The earliest transaction wins a tie.
func Largest(txs []Transaction) (Transaction, bool) {
	if len(txs) == 0 {
		return Transaction{}, false
	}

	largest := txs[0]

	for _, tx := range txs[1:] {
		if tx.AmountCents > largest.AmountCents {
			largest = tx
		}
	}

	return largest, true
}
