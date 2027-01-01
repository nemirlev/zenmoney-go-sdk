package models_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
	"github.com/stretchr/testify/require"
)

func ExampleNewExpense() {
	tx, err := models.NewExpense(42, "cash", 1, models.MustParseAmount("4.50"),
		models.WithDate("2024-02-29"), models.WithPayee("Cafe"), models.WithTags("food"))
	if err != nil {
		panic(err)
	}
	payee, _ := tx.Payee.Get()
	fmt.Printf("%s %s %s\n", tx.Date, payee, tx.Outcome)
	// Output: 2024-02-29 Cafe 4.5
}

func TestNewExpense(t *testing.T) {
	ids := []string{"food", "travel"}
	tags := models.WithTags(ids...)
	ids[0] = "changed"
	tx, err := models.NewExpense(42, "cash", 3, models.MustParseAmount("4.50"),
		models.WithDate("2024-02-29"), models.WithPayee("Cafe"), tags)
	require.NoError(t, err)
	require.True(t, tx.IsExpense())
	require.Equal(t, 42, tx.User)
	require.Equal(t, "cash", tx.IncomeAccount)
	require.Equal(t, models.Value("cash"), tx.OutcomeAccount)
	require.Equal(t, 3, tx.IncomeInstrument)
	require.Equal(t, 3, tx.OutcomeInstrument)
	require.Equal(t, models.MustParseAmount("4.50"), tx.Outcome)
	require.Zero(t, tx.Income)
	require.Equal(t, "2024-02-29", tx.Date)
	require.Equal(t, models.Value("Cafe"), tx.Payee)
	require.Equal(t, models.Value([]string{"food", "travel"}), tx.Tag)
	id, err := uuid.Parse(tx.ID)
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil(), id)

	data, err := json.Marshal(tx)
	require.NoError(t, err)
	var decoded models.Transaction
	require.NoError(t, json.Unmarshal(data, &decoded))
	require.Equal(t, tx, decoded)

	other, err := models.NewExpense(42, "cash", 3, models.MustParseAmount("4.50"), tags)
	require.NoError(t, err)
	require.NotEqual(t, tx.ID, other.ID)
	firstTags, _ := tx.Tag.Get()
	firstTags[0] = "changed"
	otherTags, _ := other.Tag.Get()
	require.Equal(t, "food", otherTags[0])
}

func TestNewExpenseAtLocalMidnight(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		now := time.Now()
		midnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
		for _, at := range []time.Time{midnight.Add(-time.Nanosecond), midnight} {
			time.Sleep(time.Until(at))
			tx, err := models.NewExpense(42, "cash", 1, models.MustParseAmount("1"))
			require.NoError(t, err)
			require.Equal(t, at.Format(time.DateOnly), tx.Date)
			require.Equal(t, at.Unix(), tx.Created)
			require.Equal(t, tx.Created, tx.Changed)
		}
	})
}

func TestNewExpenseInvalid(t *testing.T) {
	for _, tt := range []struct {
		user       int
		account    string
		instrument int
		amount     models.Amount
		opts       []models.TransactionOption
	}{
		{0, "cash", 1, models.MustParseAmount("1"), nil},
		{42, "", 1, models.MustParseAmount("1"), nil},
		{42, "cash", 0, models.MustParseAmount("1"), nil},
		{42, "cash", 1, models.MustParseAmount("0"), nil},
		{42, "cash", 1, models.MustParseAmount("-1"), nil},
		{42, "cash", 1, models.MustParseAmount("1"), []models.TransactionOption{models.WithDate("2023-02-29")}},
		{42, "cash", 1, models.MustParseAmount("1"), []models.TransactionOption{models.WithTags("")}},
		{42, "cash", 1, models.MustParseAmount("1"), []models.TransactionOption{nil}},
	} {
		tx, err := models.NewExpense(tt.user, tt.account, tt.instrument, tt.amount, tt.opts...)
		require.Error(t, err)
		require.Zero(t, tx)
	}
}
