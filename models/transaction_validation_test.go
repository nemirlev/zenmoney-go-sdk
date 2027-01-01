package models_test

import (
	"math"
	"testing"

	"github.com/nemirlev/zenmoney-go-sdk/v4/errors"
	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
	"github.com/stretchr/testify/require"
)

func TestValidateForWrite(t *testing.T) {
	income := models.Transaction{
		ID: "private-id", User: 42, Date: "2024-02-29", Created: 100, Changed: 100,
		IncomeAccount: "private-account", OutcomeAccount: models.Value("private-account"),
		IncomeInstrument: 1, OutcomeInstrument: 1, Income: models.MustParseAmount("10"), Outcome: models.MustParseAmount("0"),
		Payee: models.Value("private-payee"),
	}
	expense := income
	expense.Income, expense.Outcome = models.Amount{}, models.MustParseAmount("10")
	transfer := income
	transfer.OutcomeAccount, transfer.OutcomeInstrument, transfer.Outcome = models.Value("other"), 2, models.MustParseAmount("15")
	for name, tx := range map[string]models.Transaction{"income": income, "expense": expense, "transfer": transfer} {
		t.Run(name, func(t *testing.T) {
			require.NoError(t, tx.ValidateForWrite())
		})
	}

	var missing *models.Transaction
	require.Error(t, missing.ValidateForWrite())
	for _, tt := range []struct {
		name  string
		field string
		edit  func(*models.Transaction)
	}{
		{"deleted", "deleted", func(tx *models.Transaction) { tx.Deleted = true }},
		{"blank ID", "id", func(tx *models.Transaction) { tx.ID = " " }},
		{"user", "user", func(tx *models.Transaction) { tx.User = 0 }},
		{"missing account", "incomeAccount", func(tx *models.Transaction) { tx.IncomeAccount = "" }},
		{"nil account", "outcomeAccount", func(tx *models.Transaction) { tx.OutcomeAccount = models.Null[string]() }},
		{"blank account", "outcomeAccount", func(tx *models.Transaction) { tx.OutcomeAccount = models.Value(" ") }},
		{"missing instrument", "incomeInstrument", func(tx *models.Transaction) { tx.IncomeInstrument = 0 }},
		{"invalid instrument", "outcomeInstrument", func(tx *models.Transaction) { tx.OutcomeInstrument = -1 }},
		{"different instruments", "outcomeInstrument", func(tx *models.Transaction) { tx.OutcomeInstrument = 2 }},
		{"created", "created", func(tx *models.Transaction) { tx.Created = 0 }},
		{"changed", "changed", func(tx *models.Transaction) { tx.Changed = 99 }},
		{"non-leap year", "date", func(tx *models.Transaction) { tx.Date = "2023-02-29" }},
		{"bad format", "date", func(tx *models.Transaction) { tx.Date = "private-date" }},
		{"two zeros", "income", func(tx *models.Transaction) { tx.Income = models.MustParseAmount("0") }},
		{"two positives", "outcome", func(tx *models.Transaction) { tx.Outcome = models.MustParseAmount("10") }},
		{"no credit", "income", func(tx *models.Transaction) { *tx = transfer; tx.Income = models.MustParseAmount("0") }},
		{"no debit", "outcome", func(tx *models.Transaction) { *tx = transfer; tx.Outcome = models.MustParseAmount("0") }},
		{"negative amount", "income", func(tx *models.Transaction) { tx.Income = models.MustParseAmount("-1") }},
		{"negative operational amount", "opOutcome", func(tx *models.Transaction) { tx.OpOutcome = models.Value(models.MustParseAmount("-1")) }},
		{"missing op instrument", "opIncomeInstrument", func(tx *models.Transaction) { tx.OpIncome = models.Value(models.MustParseAmount("10")) }},
		{"invalid op instrument", "opOutcomeInstrument", func(tx *models.Transaction) { tx.OpOutcomeInstrument = models.Value(0) }},
		{"empty tag", "tag", func(tx *models.Transaction) { tx.Tag = models.Value([]string{"private-tag", ""}) }},
		{"latitude", "latitude", func(tx *models.Transaction) { tx.Latitude = models.Value(math.NaN()) }},
		{"longitude", "longitude", func(tx *models.Transaction) { tx.Longitude = models.Value(math.Inf(1)) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tx := income
			tt.edit(&tx)
			err := tx.ValidateForWrite()
			var sdkErr *errors.Error
			require.ErrorAs(t, err, &sdkErr)
			require.Equal(t, errors.ErrInvalidRequest, sdkErr.Code)
			require.ErrorContains(t, err, tt.field)
			require.NotContains(t, err.Error(), "private")
			require.NotContains(t, err.Error(), tx.Date)
		})
	}
}
