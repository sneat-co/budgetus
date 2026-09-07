// Package projection4budgetus computes derived financial values without storage.
package projection4budgetus

import (
	"errors"
	"math/big"
)

const maxTermCostMinor int64 = 9_007_199_254_740_991

// AllocateTermCost apportions a standing commitment over its active months.
// Amounts are integer minor units. The complete window is rounded half-up once;
// earlier months receive remainder cents. These are normalized economic costs,
// not inferred invoice or cash-payment dates. Attendance prices use the owner's
// occurrences instead and must never be multiplied by these period factors.
func AllocateTermCost(amountMinor, quantity int64, termUnit string, termLength int64, monthCount int) ([]int64, error) {
	if amountMinor <= 0 || amountMinor > maxTermCostMinor || quantity <= 0 || quantity > maxTermCostMinor || termLength <= 0 || termLength > maxTermCostMinor {
		return nil, errors.New("term price, quantity and length must be positive safe integers")
	}
	if monthCount < 0 || monthCount > 120 {
		return nil, errors.New("term cost window must contain zero through 120 months")
	}
	if amountMinor > maxTermCostMinor/quantity {
		return nil, errors.New("term price times quantity exceeds safe minor units")
	}
	numerator := big.NewInt(amountMinor * quantity)
	denominator := big.NewInt(termLength)
	switch termUnit {
	case "week":
		numerator.Mul(numerator, big.NewInt(52))
		denominator.Mul(denominator, big.NewInt(12))
	case "month":
	case "quarter":
		denominator.Mul(denominator, big.NewInt(3))
	case "year":
		denominator.Mul(denominator, big.NewInt(12))
	default:
		return nil, errors.New("term cannot be normalized into a standing monthly cost")
	}
	amounts := make([]int64, monthCount)
	if monthCount == 0 {
		return amounts, nil
	}
	numerator.Mul(numerator, big.NewInt(int64(monthCount)))
	total, fractionalRemainder := new(big.Int), new(big.Int)
	total.QuoRem(numerator, denominator, fractionalRemainder)
	if fractionalRemainder.Lsh(fractionalRemainder, 1).Cmp(denominator) >= 0 {
		total.Add(total, big.NewInt(1))
	}
	if total.Cmp(big.NewInt(maxTermCostMinor)) > 0 {
		return nil, errors.New("term window total exceeds safe minor units")
	}
	whole := total.Int64()
	base, remainder := whole/int64(monthCount), whole%int64(monthCount)
	for i := range amounts {
		amounts[i] = base
		if int64(i) < remainder {
			amounts[i]++
		}
	}
	return amounts, nil
}
