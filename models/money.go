package models

import (
	"math"

	"go.laravel.com/numeric"
)

// Bolivianos rounds an amount to its cents, the way a price tag shows it. The
// database drops trailing zeros, so 149.90 comes back from it as 149.9.
func Bolivianos(amount numeric.Decimal) numeric.Decimal {
	cents := math.Round(amount.Mul(numeric.MustParse("100")).Float64())

	return numeric.New(int64(cents), 2)
}
