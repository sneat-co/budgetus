package projection4budgetus

import (
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/sneat-co/budgetus/backend/dbo4budgetus"
)

const (
	AllocationStrategyNone                = "none"
	AllocationStrategyEqual               = "equal"
	AllocationStrategyPreservedProportion = "preserved_proportion"
)

// RebalanceEntryAllocations allocates total across selected IDs. Existing
// positive weights are preserved only when they describe the same selected
// set; otherwise the result is equal. Weights preserve a dimensionless ratio
// even when the entry currency changes; this function does not perform foreign
// exchange. Output and remainder ties are ID-sorted.
func RebalanceEntryAllocations(total int64, selectedIDs []string, weights []dbo4budgetus.Allocation) ([]dbo4budgetus.Allocation, string, error) {
	if total <= 0 || total > dbo4budgetus.MaxSafeMoneyMinor {
		return nil, "", errors.New("amountMinor must be a positive JavaScript-safe integer")
	}
	ids := append([]string(nil), selectedIDs...)
	sort.Strings(ids)
	if len(ids) > dbo4budgetus.MaxEntryAllocations {
		return nil, "", fmt.Errorf("allocations exceed %d", dbo4budgetus.MaxEntryAllocations)
	}
	for i, id := range ids {
		if err := validateAllocationID(id); err != nil {
			return nil, "", err
		}
		if i > 0 && ids[i-1] == id {
			return nil, "", fmt.Errorf("duplicate allocation id %q", id)
		}
	}
	if len(ids) == 0 {
		return []dbo4budgetus.Allocation{}, AllocationStrategyNone, nil
	}
	if total < int64(len(ids)) {
		return nil, "", errors.New("amountMinor is too small to give every selected allocation a positive minor unit")
	}

	weightByID := make(map[string]int64, len(weights))
	useWeights := len(weights) == len(ids)
	for _, allocation := range weights {
		if allocation.AmountMinor <= 0 || allocation.AmountMinor > dbo4budgetus.MaxSafeMoneyMinor {
			return nil, "", errors.New("allocation weight must be a positive JavaScript-safe integer")
		}
		if _, exists := weightByID[allocation.ID]; exists {
			return nil, "", fmt.Errorf("duplicate allocation weight id %q", allocation.ID)
		}
		weightByID[allocation.ID] = allocation.AmountMinor
	}
	for _, id := range ids {
		if _, ok := weightByID[id]; !ok {
			useWeights = false
		}
	}
	if !useWeights {
		weightByID = make(map[string]int64, len(ids))
		for _, id := range ids {
			weightByID[id] = 1
		}
	}

	totalWeight := new(big.Int)
	for _, id := range ids {
		totalWeight.Add(totalWeight, big.NewInt(weightByID[id]))
	}
	totalBig := big.NewInt(total)
	type part struct {
		allocation dbo4budgetus.Allocation
		remainder  *big.Int
	}
	parts := make([]part, len(ids))
	allocated := int64(0)
	for i, id := range ids {
		product := new(big.Int).Mul(totalBig, big.NewInt(weightByID[id]))
		quotient, remainder := new(big.Int), new(big.Int)
		quotient.QuoRem(product, totalWeight, remainder)
		amount := quotient.Int64()
		parts[i] = part{allocation: dbo4budgetus.Allocation{ID: id, AmountMinor: amount}, remainder: remainder}
		allocated += amount
	}
	byRemainder := append([]part(nil), parts...)
	sort.SliceStable(byRemainder, func(i, j int) bool {
		if comparison := byRemainder[i].remainder.Cmp(byRemainder[j].remainder); comparison != 0 {
			return comparison > 0
		}
		return byRemainder[i].allocation.ID < byRemainder[j].allocation.ID
	})
	addByID := make(map[string]int64, len(ids))
	for i := int64(0); i < total-allocated; i++ {
		addByID[byRemainder[i].allocation.ID]++
	}
	result := make([]dbo4budgetus.Allocation, len(parts))
	for i, p := range parts {
		p.allocation.AmountMinor += addByID[p.allocation.ID]
		if p.allocation.AmountMinor <= 0 {
			return nil, "", errors.New("every selected allocation must receive a positive minor unit")
		}
		result[i] = p.allocation
	}
	strategy := AllocationStrategyEqual
	if useWeights {
		strategy = AllocationStrategyPreservedProportion
	}
	return result, strategy, nil
}

func validateAllocationID(id string) error {
	if id == "" || !utf8.ValidString(id) || strings.TrimSpace(id) != id || len(id) > 200 || strings.Contains(id, "/") || id == "." || id == ".." || strings.HasPrefix(id, "__") && strings.HasSuffix(id, "__") {
		return fmt.Errorf("allocation id %q is invalid", id)
	}
	for _, r := range id {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("allocation id %q is invalid", id)
		}
	}
	return nil
}
