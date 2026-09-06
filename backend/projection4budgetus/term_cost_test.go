package projection4budgetus

import (
	"reflect"
	"testing"
)

func TestAllocateTermCost(t *testing.T) {
	tests := []struct {
		name, unit               string
		amount, quantity, length int64
		months                   int
		want                     []int64
	}{
		{"monthly utility", "month", 12000, 1, 1, 3, []int64{12000, 12000, 12000}},
		{"weekly two participants", "week", 100, 2, 1, 3, []int64{867, 867, 866}},
		{"six month term", "quarter", 10000, 1, 2, 3, []int64{1667, 1667, 1666}},
		{"annual half window", "year", 60000, 2, 1, 3, []int64{10000, 10000, 10000}},
		{"sub-cent month", "month", 1, 1, 2, 3, []int64{1, 1, 0}},
		{"one cent annual", "year", 1, 1, 1, 12, []int64{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}},
		{"inactive", "month", 12000, 1, 1, 0, []int64{}},
		{"largest safe amount", "month", maxTermCostMinor, 1, 1, 1, []int64{maxTermCostMinor}},
		{"large denominator", "year", maxTermCostMinor, 1, maxTermCostMinor, 12, []int64{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := AllocateTermCost(test.amount, test.quantity, test.unit, test.length, test.months)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("got %v, want %v", got, test.want)
			}
		})
	}
}

func TestAllocateTermCostRejectsInvalidOrUnsafeInputs(t *testing.T) {
	tests := []struct {
		name, unit               string
		amount, quantity, length int64
		months                   int
	}{
		{"negative amount", "month", -1, 1, 1, 1},
		{"zero amount", "month", 0, 1, 1, 1},
		{"fractionless missing quantity", "month", 100, 0, 1, 1},
		{"invalid term length", "month", 100, 1, 0, 1},
		{"unsafe amount", "month", maxTermCostMinor + 1, 1, 1, 1},
		{"unsafe quantity product", "year", maxTermCostMinor, 2, 1, 1},
		{"unsafe window total", "month", maxTermCostMinor, 1, 1, 2},
		{"weekly numerator would overflow naive int64", "week", maxTermCostMinor, 1, 1, 120},
		{"negative months", "month", 100, 1, 1, -1},
		{"excessive window", "month", 100, 1, 1, 121},
		{"attendance is not standing", "single", 100, 1, 1, 1},
		{"unknown term", "day", 100, 1, 1, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got, err := AllocateTermCost(test.amount, test.quantity, test.unit, test.length, test.months); err == nil || got != nil {
				t.Fatalf("got %v, err=%v; expected an explicit refusal", got, err)
			}
		})
	}
}
