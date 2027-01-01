package v4model

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"strconv"
	"testing"

	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
	"github.com/stretchr/testify/require"
)

// Test-only decimal. Use exact rationals as a reference implementation,
// restricting the wire representation to finite JSON decimals.
type decimal struct{ value *big.Rat }

func (d *decimal) UnmarshalJSON(data []byte) error {
	// encoding/json has validated the token. Bound work before expanding exponents.
	if len(data) > 64 {
		return errors.New("amount too long")
	}
	if i := bytes.IndexAny(data, "eE"); i >= 0 {
		exp, err := strconv.Atoi(string(data[i+1:]))
		if err != nil || exp < -64 || exp > 64 {
			return errors.New("amount exponent out of range")
		}
	}
	r, ok := new(big.Rat).SetString(string(data))
	if !ok {
		return errors.New("expected a JSON number")
	}
	d.value = r
	return nil
}

func (d decimal) MarshalJSON() ([]byte, error) {
	if d.value == nil {
		return []byte("0"), nil
	}
	places, exact := d.value.FloatPrec()
	if !exact {
		return nil, errors.New("round non-terminating result explicitly")
	}
	return []byte(d.value.FloatString(places)), nil
}

// A scaled int64 must reject both sub-unit precision and overflow.
func minorUnits(amount *big.Rat, unitsPerMajor int64) (int64, bool) {
	units := new(big.Rat).Mul(amount, big.NewRat(unitsPerMajor, 1))
	if !units.IsInt() || !units.Num().IsInt64() {
		return 0, false
	}
	return units.Num().Int64(), true
}

func TestAmountRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name, input, exact, binary string
		scale, units               int64
		fits                       bool
	}{
		{"JPY", "1250", "1250", "1250", 1, 1250, true},
		{"USD", "19.90", "19.9", "19.9", 100, 1990, true},
		{"KWD", "2.345", "2.345", "2.345", 1000, 2345, true},
		{"fractional unit", "1e-8", "0.00000001", "1e-8", 100000000, 1, true},
		{"half cent", "1.005", "1.005", "1.005", 100, 0, false},
		{"large balance", "90071992547409.93", "90071992547409.93", "90071992547409.94", 100, 9007199254740993, true},
		{"overflow", "92233720368547758.08", "92233720368547758.08", "92233720368547760", 100, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var current float64
			var d decimal
			for _, target := range []struct {
				dst  any
				want string
			}{{&current, tc.binary}, {&d, tc.exact}} {
				require.NoError(t, json.Unmarshal([]byte(tc.input), target.dst))
				out, err := json.Marshal(target.dst)
				require.NoError(t, err)
				require.Equal(t, target.want, string(out))
			}
			units, ok := minorUnits(d.value, tc.scale)
			require.Equal(t, tc.fits, ok)
			if ok {
				require.Equal(t, tc.units, units)
				out, err := json.Marshal(decimal{big.NewRat(units, tc.scale)})
				require.NoError(t, err)
				require.Equal(t, tc.exact, string(out))
			}
		})
	}
}

func TestAmountArithmetic(t *testing.T) {
	var budget float64
	var cents int64
	total := new(big.Rat)
	dime := big.NewRat(1, 10)
	for range 10000 {
		budget += 0.1
		cents += 10
		total.Add(total, dime)
	}
	require.NotEqual(t, float64(1000), budget)
	require.Equal(t, int64(100000), cents)
	require.Equal(t, "1000", total.RatString())

	// Round once at settlement, nearest with ties away from zero.
	for input, want := range map[string]string{"1.004": "1.00", "1.005": "1.01", "-1.005": "-1.01"} {
		var d decimal
		require.NoError(t, json.Unmarshal([]byte(input), &d))
		require.Equal(t, want, d.value.FloatString(2))
	}
	price := 1.005
	require.Equal(t, float64(1), math.Round(price*100)/100)
	_, err := json.Marshal(decimal{big.NewRat(1, 3)})
	require.Error(t, err)
}

func TestAmountBalance(t *testing.T) {
	for input, want := range map[string]string{
		`{}`:                `{"balance":null}`,
		`{"balance":null}`:  `{"balance":null}`,
		`{"balance":0}`:     `{"balance":0}`,
		`{"balance":-4.25}`: `{"balance":-4.25}`,
	} {
		var account struct {
			Balance *decimal `json:"balance"`
		}
		require.NoError(t, json.Unmarshal([]byte(input), &account))
		out, err := json.Marshal(account)
		require.NoError(t, err)
		require.Equal(t, want, string(out))
	}
	for _, invalid := range []string{`"4.25"`, "null", "true", "1e999999", "1e-65"} {
		require.Error(t, json.Unmarshal([]byte(invalid), new(decimal)))
	}
}

func BenchmarkAmountRoundTrip(b *testing.B) {
	input := []byte("12345.67")
	for name, dst := range map[string]any{"float64": new(float64), "decimal": new(decimal), "Amount": new(models.Amount)} {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				if err := json.Unmarshal(input, dst); err != nil {
					b.Fatal(err)
				}
				if _, err := json.Marshal(dst); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
