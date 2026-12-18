package budget

import (
	"testing"
	"time"
)

func TestTotalInRange(t *testing.T) {
	day := func(d int) time.Time {
		return time.Date(2026, time.January, d, 0, 0, 0, 0, time.UTC)
	}

	tests := []struct {
		name       string
		txs        []Transaction
		start, end time.Time
		want       int64
	}{
		{
			name:  "empty slice",
			start: day(1),
			end:   day(31),
			want:  0,
		},
		{
			name:  "single transaction is the last one",
			txs:   []Transaction{{Date: day(5), AmountCents: 500}},
			start: day(1),
			end:   day(31),
			want:  500,
		},
		{
			name: "last transaction in a multi-element slice is counted",
			txs: []Transaction{
				{Date: day(2), AmountCents: 100},
				{Date: day(3), AmountCents: 200},
				{Date: day(4), AmountCents: 300},
			},
			start: day(1),
			end:   day(31),
			want:  600,
		},
		{
			name: "out-of-range transactions are excluded",
			txs: []Transaction{
				{Date: day(1), AmountCents: 100},
				{Date: day(15), AmountCents: 200},
				{Date: day(28), AmountCents: 400},
			},
			start: day(10),
			end:   day(20),
			want:  200,
		},
		{
			name: "bounds are inclusive",
			txs: []Transaction{
				{Date: day(10), AmountCents: 100},
				{Date: day(20), AmountCents: 200},
			},
			start: day(10),
			end:   day(20),
			want:  300,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TotalInRange(tt.txs, tt.start, tt.end); got != tt.want {
				t.Errorf("TotalInRange() = %d, want %d", got, tt.want)
			}
		})
	}
}
