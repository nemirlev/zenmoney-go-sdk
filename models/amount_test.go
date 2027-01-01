package models_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
	"github.com/stretchr/testify/require"
)

func TestAmountJSON(t *testing.T) {
	for input, want := range map[string]string{
		"-0.00": "0", "0": "0", "-0.500": "-0.5", "123.4500": "123.45",
		"90071992547409.93": "90071992547409.93", "1.25E+3": "1250",
		"1e-8": "0.00000001", "1e127": "1" + strings.Repeat("0", 127),
		"1e-126": "0." + strings.Repeat("0", 125) + "1",
	} {
		t.Run(input, func(t *testing.T) {
			var a models.Amount
			require.NoError(t, json.Unmarshal([]byte(input), &a))
			require.Equal(t, want, a.String())
			require.Equal(t, models.MustParseAmount(want), a)
			data, err := json.Marshal(a)
			require.NoError(t, err)
			require.Equal(t, want, string(data))
		})
	}
}

func TestAmountRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{
		"", " ", " 1", "1\n", "+1", "01", ".5", "1.", "1/2", "0x1", "NaN", "Infinity", "-Inf",
		`"1"`, "null", "false", "[]", "{}", "1e9999999999999999999", "1e128", "1e-127",
		"0e129", strings.Repeat("9", 129),
	} {
		_, err := models.ParseAmount(input)
		require.Error(t, err, input)
	}
	require.Panics(t, func() { models.MustParseAmount("invalid") })
	original := models.MustParseAmount("3.7")
	a := original
	require.Error(t, json.Unmarshal([]byte("null"), &a))
	require.Equal(t, original, a)
	var tx models.Transaction
	require.Error(t, json.Unmarshal([]byte(`{"outcome":null}`), &tx))
}

func TestAmountArithmetic(t *testing.T) {
	var total models.Amount
	require.True(t, total.IsZero())
	require.Equal(t, 0, total.Sign())
	dime := models.MustParseAmount("0.10")
	for range 10000 {
		var err error
		total, err = total.Add(dime)
		require.NoError(t, err)
	}
	require.Equal(t, models.MustParseAmount("1000"), total)
	require.Equal(t, 1, total.Cmp(dime))
	diff, err := dime.Sub(total)
	require.NoError(t, err)
	require.Equal(t, "-999.9", diff.String())
	require.Equal(t, -1, diff.Sign())
	require.Equal(t, -1, diff.Cmp(total))
	require.Equal(t, 0, dime.Cmp(models.MustParseAmount("1e-1")))
	_, err = models.MustParseAmount(strings.Repeat("9", 128)).Add(models.MustParseAmount("1"))
	require.Error(t, err)
	for in, want := range map[string]string{"1.005": "1.01", "-1.005": "-1.01", "-0.004": "0", "999.999": "1000"} {
		rounded, err := models.MustParseAmount(in).Round(2)
		require.NoError(t, err)
		require.Equal(t, want, rounded.String())
	}
	for _, places := range []int{-1, 127} {
		_, err := dime.Round(places)
		require.Error(t, err)
	}
}

func TestAmountTransferPreservesBothLegs(t *testing.T) {
	debit := models.TransferSide{Account: "source", Instrument: 1, Amount: models.MustParseAmount("90071992547409.93")}
	credit := models.TransferSide{Account: "target", Instrument: 2, Amount: models.MustParseAmount("0.00000001")}
	tx, err := models.NewTransfer(42, debit, credit)
	require.NoError(t, err)
	out, err := json.Marshal(tx)
	require.NoError(t, err)
	require.Contains(t, string(out), `"outcome":90071992547409.93`)
	require.Contains(t, string(out), `"income":0.00000001`)
}
