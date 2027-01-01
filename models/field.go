package models

import (
	"encoding/json"
	"reflect"
)

// Field preserves an absent key, explicit JSON null or a value (including
// false, 0, "" and []). Use the omitzero JSON option on the containing field.
// Decode each record into a fresh struct. As with other Go fields, missing
// keys leave a reused destination untouched.
type Field[T any] struct {
	value T
	set   bool
	valid bool
}

// Value sets a field explicitly. Nil slices, maps, pointers and interfaces
// represent null. Use an empty, non-nil slice for an empty JSON array.
func Value[T any](v T) Field[T] {
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Invalid:
		return Null[T]()
	case reflect.Slice, reflect.Map, reflect.Pointer:
		if rv.IsNil() {
			return Null[T]()
		}
	}
	return Field[T]{value: v, set: true, valid: true}
}

// Null sets a field to explicit JSON null.
func Null[T any]() Field[T] { return Field[T]{set: true} }

// IsSet reports whether the key is present, including null.
func (f Field[T]) IsSet() bool { return f.set }

// IsNull reports whether the key is present with a null value.
func (f Field[T]) IsNull() bool { return f.set && !f.valid }

// Get returns the value and true, or the zero value and false for absent or null.
func (f Field[T]) Get() (T, bool) { return f.value, f.valid }

// IsZero allows encoding/json to omit only absent keys with omitzero.
func (f Field[T]) IsZero() bool { return !f.set }

// MarshalJSON emits the value or null. Outside an omitzero field an absent
// value also encodes as null.
func (f Field[T]) MarshalJSON() ([]byte, error) {
	if !f.valid {
		return []byte("null"), nil
	}
	return json.Marshal(f.value)
}

// UnmarshalJSON replaces the field only after successful decoding.
func (f *Field[T]) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*f = Null[T]()
		return nil
	}
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*f = Value(v)
	return nil
}
