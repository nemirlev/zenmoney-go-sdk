package models

import (
	"encoding/json"
	"errors"
	"math/big"
	"strconv"
	"strings"
)

// Amount is an exact decimal in major units of the associated instrument.
// Its zero value is zero. Equal numbers compare equal with ==. JSON uses
// unquoted numbers. Rates and percentages are separate from amounts.
type Amount struct {
	text string // canonical decimal without an exponent, empty for zero
}

const amountLimit = 128

var errAmount = errors.New("invalid or out-of-range decimal amount")

// ParseAmount accepts a JSON number, including scientific notation. Both
// the input and the normalized decimal must fit in 128 bytes. Exponents are
// limited to ±128. No conversion through floating point or rounding occurs.
func ParseAmount(s string) (Amount, error) {
	if len(s) == 0 || len(s) > amountLimit || (s[0] != '-' && (s[0] < '0' || s[0] > '9')) ||
		strings.TrimSpace(s) != s || !json.Valid([]byte(s)) {
		return Amount{}, errAmount
	}
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		exp, err := strconv.Atoi(s[i+1:])
		if err != nil || exp < -amountLimit || exp > amountLimit {
			return Amount{}, errAmount
		}
		r, ok := new(big.Rat).SetString(s)
		if !ok {
			return Amount{}, errAmount
		}
		return fromRat(r)
	}
	return normalizeAmount(s)
}

// MustParseAmount panics for invalid input. Use it only for known literals.
func MustParseAmount(s string) Amount {
	a, err := ParseAmount(s)
	if err != nil {
		panic(err)
	}
	return a
}

func normalizeAmount(s string) (Amount, error) {
	if strings.Contains(s, ".") {
		s = strings.TrimSuffix(strings.TrimRight(s, "0"), ".")
	}
	if s == "0" || s == "-0" {
		return Amount{}, nil
	}
	if len(s) > amountLimit {
		return Amount{}, errAmount
	}
	return Amount{text: s}, nil
}

// String returns the decimal without trailing fractional zeros.
func (a Amount) String() string {
	if a.IsZero() {
		return "0"
	}
	return a.text
}

// IsZero reports whether the amount is zero.
func (a Amount) IsZero() bool { return a.text == "" }

// Sign returns -1, 0 or 1 for a negative, zero or positive amount.
func (a Amount) Sign() int {
	if a.IsZero() {
		return 0
	}
	if a.text[0] == '-' {
		return -1
	}
	return 1
}

func (a Amount) rat() *big.Rat {
	r, _ := new(big.Rat).SetString(a.String()) // validated by ParseAmount
	return r
}

// All callers produce terminating decimals.
func fromRat(r *big.Rat) (Amount, error) {
	places, _ := r.FloatPrec()
	return normalizeAmount(r.FloatString(places))
}

// Cmp returns -1, 0 or 1 if a is less than, equal to or greater than b.
func (a Amount) Cmp(b Amount) int { return a.rat().Cmp(b.rat()) }

// Add sums amounts in the same instrument. It reports an error on overflow.
func (a Amount) Add(b Amount) (Amount, error) { return fromRat(new(big.Rat).Add(a.rat(), b.rat())) }

// Sub subtracts b in the same instrument. It reports an error on overflow.
func (a Amount) Sub(b Amount) (Amount, error) { return fromRat(new(big.Rat).Sub(a.rat(), b.rat())) }

// Round rounds to the nearest value at 0 to 126 decimal places, with ties
// away from zero. The caller chooses the scale of the instrument.
func (a Amount) Round(places int) (Amount, error) {
	if places < 0 || places > amountLimit-2 {
		return Amount{}, errAmount
	}
	return normalizeAmount(a.rat().FloatString(places))
}

// MarshalJSON emits an unquoted decimal number.
func (a Amount) MarshalJSON() ([]byte, error) { return []byte(a.String()), nil }

// UnmarshalJSON requires a number. Use Field[Amount] for nullable amounts.
func (a *Amount) UnmarshalJSON(data []byte) error {
	parsed, err := ParseAmount(string(data))
	if err != nil {
		return err
	}
	*a = parsed
	return nil
}
