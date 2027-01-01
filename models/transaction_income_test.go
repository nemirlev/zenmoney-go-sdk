package models_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"uuid"

	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
	"github.com/stretchr/testify/require"
)

func ExampleNewIncome() {
	tx, err := models.NewIncome(42, "checking", 1, models.MustParseAmount("1250"), models.WithPayee("Example employer"))
	if err != nil {
		panic(err)
	}
	payee, _ := tx.Payee.Get()
	fmt.Printf("%s +%s\n", payee, tx.Income)
	// Output: Example employer +1250
}

func TestNewIncomeJSON(t *testing.T) {
	tx, err := models.NewIncome(42, "checking", 3, models.MustParseAmount("1250.75"),
		models.WithDate("2026-03-01"), models.WithPayee("Studio"), models.WithTags("work", "bonus"))
	require.NoError(t, err)
	require.True(t, tx.IsIncome())
	_, err = uuid.Parse(tx.ID)
	require.NoError(t, err)
	require.Positive(t, tx.Created)
	require.Equal(t, tx.Created, tx.Changed)

	data, err := json.Marshal(tx)
	require.NoError(t, err)
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &fields))
	for key, want := range map[string]string{
		"id": fmt.Sprintf("%q", tx.ID), "user": "42", "date": `"2026-03-01"`,
		"incomeAccount": `"checking"`, "outcomeAccount": `"checking"`,
		"incomeInstrument": "3", "outcomeInstrument": "3",
		"income": "1250.75", "outcome": "0",
		"payee": `"Studio"`, "tag": `["work","bonus"]`,
	} {
		require.JSONEq(t, want, string(fields[key]), key)
	}
}

func TestNewIncomeInvalidAmount(t *testing.T) {
	for _, amount := range []models.Amount{{}, models.MustParseAmount("-1")} {
		tx, err := models.NewIncome(42, "checking", 3, amount)
		require.ErrorContains(t, err, "income")
		require.Zero(t, tx)
	}
}
