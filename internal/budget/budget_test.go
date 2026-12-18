package budget_test

import (
	"testing"

	"github.com/craigsloggett-lab/budget-dashboard/internal/budget"
)

func TestLargest(t *testing.T) {
	tests := []struct {
		name   string
		txs    []budget.Transaction
		want   budget.Transaction
		wantOK bool
	}{
		{
			name: "nil slice reports none",
			txs:  nil,
		},
		{
			name:   "single transaction is the largest",
			txs:    []budget.Transaction{{AmountCents: 500, Category: "a"}},
			want:   budget.Transaction{AmountCents: 500, Category: "a"},
			wantOK: true,
		},
		{
			name: "picks the largest among several",
			txs: []budget.Transaction{
				{AmountCents: 100, Category: "a"},
				{AmountCents: 900, Category: "b"},
				{AmountCents: 300, Category: "c"},
			},
			want:   budget.Transaction{AmountCents: 900, Category: "b"},
			wantOK: true,
		},
		{
			name: "negative amounts compare by value",
			txs: []budget.Transaction{
				{AmountCents: -500, Category: "a"},
				{AmountCents: -100, Category: "b"},
			},
			want:   budget.Transaction{AmountCents: -100, Category: "b"},
			wantOK: true,
		},
		{
			name: "earliest wins a tie",
			txs: []budget.Transaction{
				{AmountCents: 200, Category: "first"},
				{AmountCents: 200, Category: "second"},
			},
			want:   budget.Transaction{AmountCents: 200, Category: "first"},
			wantOK: true,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			got, ok := budget.Largest(testCase.txs)
			if ok != testCase.wantOK {
				t.Fatalf("Largest() ok = %v, want %v", ok, testCase.wantOK)
			}

			if got != testCase.want {
				t.Errorf("Largest() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
