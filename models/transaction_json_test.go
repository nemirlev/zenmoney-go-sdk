package models_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
	"github.com/stretchr/testify/require"
)

func TestTransactionJSONRoundTrip(t *testing.T) {
	fields := []struct {
		key       string
		zero      string
		populated string
	}{
		{"payee", `""`, `"Книжная лавка"`},
		{"originalPayee", `""`, `"Bookshop"`},
		{"source", `""`, `"manual"`},
		{"comment", `""`, `"Two books"`},
		{"qrCode", `""`, `"receipt-1"`},
		{"outcomeAccount", `""`, `"account-2"`},
		{"incomeBankID", `""`, `"credit-1"`},
		{"outcomeBankID", `""`, `"debit-1"`},
		{"viewed", `false`, `true`},
		{"hold", `false`, `true`},
		{"opIncome", `0`, `12.75`},
		{"opOutcome", `0`, `8.25`},
		{"opIncomeInstrument", `0`, `3`},
		{"opOutcomeInstrument", `0`, `5`},
		{"latitude", "0", "33.5"},
		{"longitude", "0", "-77.25"},
		{"merchant", `""`, `"merchant-1"`},
		{"reminderMarker", `""`, `"marker-1"`},
		{"tag", `[]`, `["books","gifts"]`},
	}

	for _, field := range fields {
		withValue := func(value string) string {
			return fmt.Sprintf(`{%q:%s}`, field.key, value)
		}
		for _, tc := range []struct {
			name  string
			input string
			want  string
		}{
			{"missing", "{}", ""},
			{"null", withValue(`null`), "null"},
			{"zero", withValue(field.zero), field.zero},
			{"populated", withValue(field.populated), field.populated},
		} {
			t.Run(field.key+"/"+tc.name, func(t *testing.T) {
				got := roundTripFields(t, tc.input, &models.Transaction{})
				if tc.want == "" {
					require.NotContains(t, got, field.key)
					return
				}
				require.Contains(t, got, field.key)
				require.JSONEq(t, tc.want, string(got[field.key]))
			})
		}
	}
}

func TestMCCJSONRoundTrip(t *testing.T) {
	for _, input := range []string{
		`{}`, `{"mcc":null}`, `{"mcc":0}`, `{"mcc":5942}`,
	} {
		var want map[string]json.RawMessage
		require.NoError(t, json.Unmarshal([]byte(input), &want))
		for _, model := range []any{&models.Transaction{}, &models.Merchant{}} {
			got := roundTripFields(t, input, model)
			require.Equal(t, want["mcc"], got["mcc"])
		}
	}
}

func roundTripFields(t *testing.T, input string, model any) map[string]json.RawMessage {
	t.Helper()

	require.NoError(t, json.Unmarshal([]byte(input), model))
	encoded, err := json.Marshal(model)
	require.NoError(t, err)

	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(encoded, &fields))
	return fields
}
