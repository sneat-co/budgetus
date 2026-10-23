package projection4budgetus

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
)

func TestRebalanceEntryAllocationsPreservesWeightsExactly(t *testing.T) {
	got, strategy, err := RebalanceEntryAllocations(121, []string{"b", "a"}, []dbo4budgetus.Allocation{{ID: "a", AmountMinor: 70}, {ID: "b", AmountMinor: 30}})
	if err != nil {
		t.Fatal(err)
	}
	want := []dbo4budgetus.Allocation{{ID: "a", AmountMinor: 85}, {ID: "b", AmountMinor: 36}}
	if strategy != AllocationStrategyPreservedProportion || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v %q, want %#v", got, strategy, want)
	}
}

func TestRebalanceEntryAllocationsUsesBigProductsAndStableIDTies(t *testing.T) {
	max := dbo4budgetus.MaxSafeMoneyMinor
	got, strategy, err := RebalanceEntryAllocations(max, []string{"z", "a"}, []dbo4budgetus.Allocation{{ID: "z", AmountMinor: max}, {ID: "a", AmountMinor: max}})
	if err != nil {
		t.Fatal(err)
	}
	want := []dbo4budgetus.Allocation{{ID: "a", AmountMinor: max/2 + 1}, {ID: "z", AmountMinor: max / 2}}
	if strategy != AllocationStrategyPreservedProportion || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v %q, want %#v", got, strategy, want)
	}
}

func TestRebalanceEntryAllocationsChangedSetSplitsEqually(t *testing.T) {
	got, strategy, err := RebalanceEntryAllocations(5, []string{"c", "a", "b"}, []dbo4budgetus.Allocation{{ID: "a", AmountMinor: 7}, {ID: "b", AmountMinor: 3}})
	if err != nil {
		t.Fatal(err)
	}
	want := []dbo4budgetus.Allocation{{ID: "a", AmountMinor: 2}, {ID: "b", AmountMinor: 2}, {ID: "c", AmountMinor: 1}}
	if strategy != AllocationStrategyEqual || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v %q, want %#v", got, strategy, want)
	}
}

func TestRebalanceEntryAllocationsRejectsInvalidInputs(t *testing.T) {
	tooManyIDs := make([]string, dbo4budgetus.MaxEntryAllocations+1)
	for i := range tooManyIDs {
		tooManyIDs[i] = fmt.Sprintf("id-%d", i)
	}

	for name, run := range map[string]func() error{
		"too few units": func() error { _, _, err := RebalanceEntryAllocations(1, []string{"a", "b"}, nil); return err },
		"duplicate":     func() error { _, _, err := RebalanceEntryAllocations(2, []string{"a", "a"}, nil); return err },
		"too many ids":  func() error { _, _, err := RebalanceEntryAllocations(100, tooManyIDs, nil); return err },
		"invalid id":    func() error { _, _, err := RebalanceEntryAllocations(10, []string{"bad/id"}, nil); return err },
		"control char":  func() error { _, _, err := RebalanceEntryAllocations(10, []string{"bad\x00id"}, nil); return err },
		"negative weight": func() error {
			_, _, err := RebalanceEntryAllocations(10, []string{"a"}, []dbo4budgetus.Allocation{{ID: "a", AmountMinor: -1}})
			return err
		},
		"duplicate weight": func() error {
			_, _, err := RebalanceEntryAllocations(10, []string{"a"}, []dbo4budgetus.Allocation{{ID: "a", AmountMinor: 5}, {ID: "a", AmountMinor: 5}})
			return err
		},
		"weight starves allocation": func() error {
			_, _, err := RebalanceEntryAllocations(2, []string{"a", "b"}, []dbo4budgetus.Allocation{{ID: "a", AmountMinor: 1000000}, {ID: "b", AmountMinor: 1}})
			return err
		},
		"unsafe product input": func() error {
			_, _, err := RebalanceEntryAllocations(dbo4budgetus.MaxSafeMoneyMinor+1, []string{"a"}, nil)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			if err := run(); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestRebalanceEntryAllocationsEmpty(t *testing.T) {
	got, strategy, err := RebalanceEntryAllocations(10, []string{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strategy != AllocationStrategyNone || len(got) != 0 {
		t.Fatalf("expected None strategy and empty slice, got: %q, %+v", strategy, got)
	}
}
