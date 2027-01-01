package models_test

import (
	"fmt"
	"testing"

	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
	"github.com/stretchr/testify/require"
)

func ExampleNewTransfer() {
	// Synthetic instrument IDs for USD and EUR.
	usd := models.TransferSide{Account: "dollar-account", Instrument: 1, Amount: models.MustParseAmount("100")}
	eur := models.TransferSide{Account: "euro-account", Instrument: 2, Amount: models.MustParseAmount("92.50")}
	tx, err := models.NewTransfer(42, usd, eur)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s USD -> %s EUR\n", tx.Outcome, tx.Income)
	// Output: 100 USD -> 92.5 EUR
}

func TestNewTransfer(t *testing.T) {
	cash := models.TransferSide{Account: "cash", Instrument: 1, Amount: models.MustParseAmount("100")}
	bank := models.TransferSide{Account: "bank", Instrument: 1, Amount: models.MustParseAmount("100")}
	foreign := models.TransferSide{Account: "foreign", Instrument: 2, Amount: models.MustParseAmount("92.50")}
	for _, tt := range []struct {
		name     string
		from, to models.TransferSide
	}{
		{"same currency", cash, bank},
		{"exchange", bank, foreign},
		{"reversed", foreign, bank},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tx, err := models.NewTransfer(42, tt.from, tt.to, models.WithDate("2026-03-01"), models.WithTags("trip"))
			require.NoError(t, err)
			require.True(t, tx.IsTransfer())
			require.NotEmpty(t, tx.ID)
			require.Equal(t, 42, tx.User)
			require.Positive(t, tx.Created)
			require.Equal(t, tx.Created, tx.Changed)
			require.Equal(t, "2026-03-01", tx.Date)
			require.Equal(t, models.Value([]string{"trip"}), tx.Tag)
			require.Equal(t, models.Value(tt.from.Account), tx.OutcomeAccount)
			require.Equal(t, tt.from.Instrument, tx.OutcomeInstrument)
			require.Equal(t, tt.from.Amount, tx.Outcome)
			require.Equal(t, tt.to.Account, tx.IncomeAccount)
			require.Equal(t, tt.to.Instrument, tx.IncomeInstrument)
			require.Equal(t, tt.to.Amount, tx.Income)
		})
	}
}

func TestNewTransferInvalid(t *testing.T) {
	valid := models.TransferSide{Account: "bank", Instrument: 1, Amount: models.MustParseAmount("100")}
	for _, bad := range []models.TransferSide{
		valid,
		{Account: "bank", Instrument: 1, Amount: models.MustParseAmount("0")}, // Would otherwise look like an expense or income.
		{Instrument: 2, Amount: models.MustParseAmount("10")},
		{Account: "cash", Amount: models.MustParseAmount("10")},
		{Account: "cash", Instrument: 2, Amount: models.MustParseAmount("0")},
		{Account: "cash", Instrument: 2, Amount: models.MustParseAmount("-10")},
	} {
		tx, err := models.NewTransfer(42, bad, valid)
		require.Error(t, err)
		require.Zero(t, tx)
		tx, err = models.NewTransfer(42, valid, bad)
		require.Error(t, err)
		require.Zero(t, tx)
	}
}
