package v4model

import (
	"encoding/json"
	"maps"
	"os"
	"testing"

	"github.com/nemirlev/zenmoney-go-sdk/v3/models"
	"github.com/stretchr/testify/require"
)

// Only an absent key skips UnmarshalJSON. omitzero consults IsZero before
// calling MarshalJSON, so explicit null and the zero value of T both survive.
type field[T any] struct {
	present bool
	value   *T
}

func (f field[T]) IsZero() bool { return !f.present }

func (f *field[T]) UnmarshalJSON(data []byte) error {
	var value *T
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = field[T]{present: true, value: value}
	return nil
}

func (f field[T]) MarshalJSON() ([]byte, error) { return json.Marshal(f.value) }

// Overlay representative fields on the complete record for an unrelated edit.
type transaction struct {
	models.Transaction
	Payee    field[string]   `json:"payee,omitzero"`
	Hold     field[bool]     `json:"hold,omitzero"`
	OpIncome field[decimal]  `json:"opIncome,omitzero"`
	Tag      field[[]string] `json:"tag,omitzero"`
	MCC      field[int]      `json:"mcc,omitzero"`
}

func TestPresenceAcrossEdit(t *testing.T) {
	data, err := os.ReadFile("../../example.json")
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
			var tx transaction
			require.NoError(t, json.Unmarshal(input, &tx))
			tx.Comment = new("edited")
			row["comment"] = json.RawMessage(`"edited"`)
			out, err := json.Marshal(tx)
			require.NoError(t, err)
			var got map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(out, &got))
			require.Equal(t, row, got)
		})
	}
}

func TestEditableFixtureV3(t *testing.T) {
	data, err := os.ReadFile("../../example.json")
	require.NoError(t, err)
	var before map[string]any
	require.NoError(t, json.Unmarshal(data, &before))
	var response models.Response
	require.NoError(t, json.Unmarshal(data, &response))
	encoded, err := json.Marshal(response)
	require.NoError(t, err)
	// The two keys invented on a v3 round trip through all seven editable entities.
	before["tag"].([]any)[0].(map[string]any)["archive"] = false
	before["merchant"].([]any)[0].(map[string]any)["mcc"] = nil
	want, err := json.Marshal(before)
	require.NoError(t, err)
	require.JSONEq(t, string(want), string(encoded))
}

func TestPresenceOtherEntities(t *testing.T) {
	type sample struct {
		Balance  field[decimal] `json:"balance,omitzero"`
		Required field[bool]    `json:"required,omitzero"`
		StaticID field[string]  `json:"staticId,omitzero"`
		MCC      field[int]     `json:"mcc,omitzero"`
		Tag      field[string]  `json:"tag,omitzero"`
		Step     field[int]     `json:"step,omitzero"`
		Comment  field[string]  `json:"comment,omitzero"`
	}
	for _, input := range []string{
		`{}`,
		`{"balance":null,"required":null,"staticId":null,"mcc":null,"tag":null,"step":null,"comment":null}`,
		`{"balance":0,"required":false,"staticId":"84","mcc":0,"tag":"00000000-0000-0000-0000-000000000000","step":0,"comment":""}`,
	} {
		var record sample
		require.NoError(t, json.Unmarshal([]byte(input), &record))
		out, err := json.Marshal(record)
		require.NoError(t, err)
		require.Equal(t, input, string(out))
	}
}
