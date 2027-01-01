package models_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/nemirlev/zenmoney-go-sdk/v3/models"
	"github.com/stretchr/testify/require"
)

func TestTransactionJSONRoundTrip(t *testing.T) {
	// In v3, null and missing keys both become Go zero values. For scalars
	// these are indistinguishable from explicit zeros. Nil pointers and slices
	// encode as null, so an empty string or tag list can still round-trip.
	fields := []struct {
		key               string
		wantNullOrMissing string
		zero              string
		populated         string
	}{
		{"payee", `""`, `""`, `"Книжная лавка"`},
		{"originalPayee", `""`, `""`, `"Bookshop"`},
		{"source", `""`, `""`, `"manual"`},
		{"comment", `null`, `""`, `"Two books"`},
		{"qrCode", `null`, `""`, `"receipt-1"`},
		{"incomeAccount", `""`, `""`, `"account-1"`},
		{"outcomeAccount", `null`, `""`, `"account-2"`},
		{"incomeBankID", `null`, `""`, `"credit-1"`},
		{"outcomeBankID", `null`, `""`, `"debit-1"`},
		{"deleted", `false`, `false`, `true`},
		{"viewed", `false`, `false`, `true`},
		{"hold", `false`, `false`, `true`},
		{"opIncome", `0`, `0`, `12.75`},
		{"opOutcome", `0`, `0`, `8.25`},
		{"opIncomeInstrument", `null`, `0`, `3`},
		{"opOutcomeInstrument", `null`, `0`, `5`},
		{"tag", `null`, `[]`, `["books","gifts"]`},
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
			{"missing", `{}`, field.wantNullOrMissing},
			{"null", withValue(`null`), field.wantNullOrMissing},
			{"zero", withValue(field.zero), field.zero},
			{"populated", withValue(field.populated), field.populated},
		} {
			t.Run(field.key+"/"+tc.name, func(t *testing.T) {
				got := roundTripFields(t, tc.input, &models.Transaction{})
				require.Contains(t, got, field.key)
				require.JSONEq(t, tc.want, string(got[field.key]))
			})
		}
	}
}

func TestMCCJSONRoundTrip(t *testing.T) {
	// Transaction has no mcc field in v3, so decoding drops the key.
	// Merchant.MCC preserves explicit codes but encodes a missing key as null.
	for _, tc := range []struct {
		name         string
		input        string
		wantMerchant string
	}{
		{"missing", `{}`, `null`},
		{"null", `{"mcc":null}`, `null`},
		{"zero", `{"mcc":0}`, `0`},
		{"populated", `{"mcc":5942}`, `5942`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			transaction := roundTripFields(t, tc.input, &models.Transaction{})
			require.NotContains(t, transaction, "mcc")

			merchant := roundTripFields(t, tc.input, &models.Merchant{})
			require.Contains(t, merchant, "mcc")
			require.JSONEq(t, tc.wantMerchant, string(merchant["mcc"]))
		})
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
