package nullable

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"reflect"
)

type Bool struct {
	value    bool
	hasValue bool
}

func NewBool(b, hasValue bool) Bool {
	return Bool{
		value:    b,
		hasValue: hasValue,
	}
}

func BoolFrom(b bool) Bool {
	return NewBool(b, true)
}

func BoolFromPtr(b *bool) Bool {
	if b == nil {
		return NewBool(false, false)
	}
	return NewBool(*b, true)
}

func (f *Bool) Equal(n2 Bool) bool {
	if f.HasValue() == false && n2.HasValue() == false {
		return true
	}

	if f.HasValue() == false || n2.HasValue() == false {
		return false
	}

	return f.GetValue() == n2.GetValue()
}

func (b *Bool) SetFromDto(sqlBool sql.NullBool) {
	(*b).hasValue = sqlBool.Valid
	(*b).value = sqlBool.Bool
}

func NewBoolFromDto(sqlBool sql.NullBool) Bool {
	return Bool{value: sqlBool.Bool, hasValue: sqlBool.Valid}
}

func (b Bool) GetValue() bool {
	return b.value
}

func (b *Bool) UnmarshalJSON(data []byte) error {
	var err error
	var value interface{}
	if err = json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch tempValue := value.(type) {
	case bool:
		b.value = tempValue
	case nil:
		b.hasValue = false
		return nil
	default:
		err = fmt.Errorf(jsonUnmarshalErrorBool, reflect.TypeOf(value).Name())
	}
	b.hasValue = err == nil
	return err
}

func (b *Bool) UnmarshalText(text []byte) error {
	str := string(text)
	switch str {
	case "", "null":
		b.hasValue = false
		return nil
	case "true":
		b.value = true
	case "false":
		b.value = false
	default:
		b.hasValue = false
		return errors.New(xmlUnmarshalErrorBool + str)
	}
	b.hasValue = true
	return nil
}

func (b Bool) MarshalJSON() ([]byte, error) {
	if !b.hasValue {
		return []byte("null"), nil
	}

	if b.value {
		return []byte("true"), nil
	}
	return []byte("false"), nil
}

func (b Bool) MarshalText() ([]byte, error) {
	if b.value {
		return []byte("true"), nil
	}
	return []byte("false"), nil
}

func (b *Bool) SetValue(v bool) {
	b.value = v
	b.hasValue = true
}

func (b Bool) Ptr() *bool {
	if !b.hasValue {
		return nil
	}
	return &b.value
}

func (b Bool) HasValue() bool {
	return b.hasValue
}

func (b Bool) EncodeValues(key string, v *url.Values) error {
	if !b.HasValue() {
		return nil
	}

	value := b.GetValue()

	var valueString string

	switch value {
	case true:
		valueString = "true"
	case false:
		valueString = "false"
	}

	v.Add(key, valueString)

	return nil
}

func SetValueOrNilSqlBool(nullBool sql.NullBool) *bool {
	if nullBool.Valid {
		tempValue := nullBool.Bool
		return &tempValue
	}
	return nil
}

func SetValueOrNilBool(nullBool Bool) *bool {
	if nullBool.HasValue() {
		tempValue := nullBool.GetValue()
		return &tempValue
	}
	return nil
}
