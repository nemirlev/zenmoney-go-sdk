package models_test

import (
	"testing"

	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
	"github.com/stretchr/testify/require"
)

func TestTransactionKind(t *testing.T) {
	for _, tt := range []struct {
		name string
		tx   *models.Transaction
		want string
	}{
		{"nil", nil, ""},
		{"missing outcome", &models.Transaction{IncomeAccount: "a", Income: models.MustParseAmount("1")}, ""},
		{"empty income", &models.Transaction{OutcomeAccount: models.Value("a"), Income: models.MustParseAmount("1"), Outcome: models.MustParseAmount("1")}, ""},
		{"empty outcome", &models.Transaction{IncomeAccount: "a", OutcomeAccount: models.Value(""), Income: models.MustParseAmount("1"), Outcome: models.MustParseAmount("1")}, ""},
		{"both empty", &models.Transaction{OutcomeAccount: models.Value(""), Outcome: models.MustParseAmount("1")}, ""},
		{"income", &models.Transaction{IncomeAccount: "a", OutcomeAccount: models.Value("a"), Income: models.MustParseAmount("1")}, "income"},
		{"expense", &models.Transaction{IncomeAccount: "a", OutcomeAccount: models.Value("a"), Outcome: models.MustParseAmount("2")}, "expense"},
		{"zero", &models.Transaction{IncomeAccount: "a", OutcomeAccount: models.Value("a")}, ""},
		{"ambiguous", &models.Transaction{IncomeAccount: "a", OutcomeAccount: models.Value("a"), Income: models.MustParseAmount("1"), Outcome: models.MustParseAmount("2")}, ""},
		{"one-sided", &models.Transaction{IncomeAccount: "a", OutcomeAccount: models.Value("b"), Income: models.MustParseAmount("1")}, ""},
		{"negative", &models.Transaction{IncomeAccount: "a", OutcomeAccount: models.Value("b"), Income: models.MustParseAmount("1"), Outcome: models.MustParseAmount("-1")}, ""},
		{"transfer", &models.Transaction{IncomeAccount: "a", OutcomeAccount: models.Value("b"), Income: models.MustParseAmount("2"), Outcome: models.MustParseAmount("2")}, "transfer"},
		{"exchange", &models.Transaction{IncomeAccount: "a", OutcomeAccount: models.Value("b"), Income: models.MustParseAmount("90"), Outcome: models.MustParseAmount("1"),
			IncomeInstrument: 1, OutcomeInstrument: 2}, "transfer"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want == "income", tt.tx.IsIncome())
			require.Equal(t, tt.want == "expense", tt.tx.IsExpense())
			require.Equal(t, tt.want == "transfer", tt.tx.IsTransfer())
			if tt.tx != nil {
				tt.tx.Deleted = true
				require.False(t, tt.tx.IsIncome() || tt.tx.IsExpense() || tt.tx.IsTransfer())
			}
		})
	}
}
