package models_test

import (
	"encoding/json"
	"maps"
	"os"
	"testing"

	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
	"github.com/stretchr/testify/require"
)

func TestPresenceAcrossEdit(t *testing.T) {
	data, err := os.ReadFile("../example.json")
	require.NoError(t, err)
	var fixture struct {
		Transaction []map[string]json.RawMessage `json:"transaction"`
	}
	require.NoError(t, json.Unmarshal(data, &fixture))
	require.NotEmpty(t, fixture.Transaction)
	for name, patch := range map[string]string{
		"missing":   `{}`,
		"null":      `{"payee":null,"hold":null,"opIncome":null,"tag":null,"mcc":null}`,
		"zero":      `{"payee":"","hold":false,"opIncome":0,"tag":[],"mcc":0}`,
		"populated": `{"payee":"Cafe","hold":true,"opIncome":12.345,"tag":["food"],"mcc":5812}`,
	} {
		t.Run(name, func(t *testing.T) {
			row := maps.Clone(fixture.Transaction[0])
			for _, key := range []string{"payee", "hold", "opIncome", "tag", "mcc"} {
				delete(row, key)
			}
			require.NoError(t, json.Unmarshal([]byte(patch), &row))
			input, err := json.Marshal(row)
			require.NoError(t, err)
			var tx models.Transaction
			require.NoError(t, json.Unmarshal(input, &tx))
			tx.Comment = models.Value("edited")
			row["comment"] = json.RawMessage(`"edited"`)
			out, err := json.Marshal(tx)
			require.NoError(t, err)
			var got map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(out, &got))
			require.Equal(t, row, got)
		})
	}
}

func TestFieldStates(t *testing.T) {
	var f models.Field[bool]
	require.False(t, f.IsSet())
	require.False(t, f.IsNull())
	_, ok := f.Get()
	require.False(t, ok)
	f = models.Value(false)
	require.True(t, f.IsSet())
	require.False(t, f.IsNull())
	v, ok := f.Get()
	require.True(t, ok)
	require.False(t, v)
	require.Error(t, json.Unmarshal([]byte(`"bad"`), &f))
	require.Equal(t, models.Value(false), f)
	require.NoError(t, json.Unmarshal([]byte("null"), &f))
	require.True(t, f.IsSet())
	require.True(t, f.IsNull())
	_, ok = f.Get()
	require.False(t, ok)
	require.True(t, models.Value([]string(nil)).IsNull())
	require.False(t, models.Value([]string{}).IsNull())
}

func TestEditableFieldRoundTrips(t *testing.T) {
	for _, tc := range []struct {
		entity     string
		model      func() any
		key, value string
	}{
		{"account", func() any { return new(models.Account) }, "balance", "0"},
		{"account", func() any { return new(models.Account) }, "creditLimit", "90071992547409.93"},
		{"account", func() any { return new(models.Account) }, "syncID", "[]"},
		{"tag", func() any { return new(models.Tag) }, "required", "false"},
		{"tag", func() any { return new(models.Tag) }, "staticId", `"84"`},
		{"merchant", func() any { return new(models.Merchant) }, "mcc", "0"},
		{"budget", func() any { return new(models.Budget) }, "tag", `"00000000-0000-0000-0000-000000000000"`},
		{"reminder", func() any { return new(models.Reminder) }, "step", "0"},
		{"reminder", func() any { return new(models.Reminder) }, "points", "[]"},
		{"reminderMarker", func() any { return new(models.ReminderMarker) }, "comment", `""`},
	} {
		t.Run(tc.entity+"/"+tc.key, func(t *testing.T) {
			for _, value := range []string{"", "null", tc.value} {
				input := "{}"
				if value != "" {
					input = `{"` + tc.key + `":` + value + `}`
				}
				fields := roundTripFields(t, input, tc.model())
				require.Equal(t, value, string(fields[tc.key]))
			}
		})
	}
}

func TestNewExpenseNullableDefaults(t *testing.T) {
	tx, err := models.NewExpense(1, "cash", 2, models.MustParseAmount("1"))
	require.NoError(t, err)
	require.True(t, tx.Payee.IsNull())
	require.True(t, tx.Tag.IsNull())
	require.True(t, tx.OpIncome.IsNull())
	require.True(t, tx.Comment.IsNull())

	tx, err = models.NewExpense(1, "cash", 2, models.MustParseAmount("1"), models.WithPayee(""), models.WithTags())
	require.NoError(t, err)
	require.Equal(t, models.Value(""), tx.Payee)
	require.Equal(t, models.Value([]string{}), tx.Tag)
}
