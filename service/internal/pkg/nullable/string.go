package nullable

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"reflect"
	"strings"
)

type String struct {
	value    string
	hasValue bool
}

func NewString(s string, hasValue bool) String {
	return String{
		value:    s,
		hasValue: hasValue,
	}
}

func StringFrom(s string) String {
	return NewString(s, true)
}

func StringFromPtr(s *string) String {
	if s == nil {
		return NewString("", false)
	}
	return NewString(*s, true)
}

func (f *String) Equal(n2 String) bool {
	if f.HasValue() == false && n2.HasValue() == false {
		return true
	}

	if f.HasValue() == false || n2.HasValue() == false {
		return false
	}

	return f.GetValue() == n2.GetValue()
}

func (s *String) SetFromDto(sqlInt64 sql.NullString) {
	(*s).hasValue = sqlInt64.Valid
	(*s).value = sqlInt64.String
}

func NewStringFromDto(sqlString sql.NullString) String {
	return String{value: sqlString.String, hasValue: sqlString.Valid}
}

func (s String) GetValue() string {
	return s.value
}

func (s *String) UnmarshalJSON(data []byte) error {
	var err error
	var value interface{}
	if err = json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch tempValue := value.(type) {
	case string:
		s.value = tempValue
	case nil:
		s.hasValue = false
		return nil
	default:
		err = fmt.Errorf(jsonUnmarshalErrorString, reflect.TypeOf(value).Name())
	}
	s.hasValue = err == nil
	return err
}

func (s String) MarshalJSON() ([]byte, error) {
	if s.hasValue {
		return json.Marshal(s.value)
	}
	return []byte("null"), nil
}

func (s String) MarshalText() ([]byte, error) {
	if s.hasValue {
		return []byte(s.value), nil
	}
	return []byte{}, nil
}

func (s *String) UnmarshalText(text []byte) error {
	var err error
	if string(text) == "null" || string(text) == "" {
		s.value = ""
		s.hasValue = false
		return nil
	}
	s.value = string(text)
	s.hasValue = err == nil
	return nil
}

func (s *String) SetValue(v string) {
	s.value = v
	s.hasValue = true
}

func (s String) Ptr() *string {
	if s.hasValue {
		return &s.value
	}
	return nil
}

func (s String) HasValue() bool {
	return s.hasValue
}

func (s String) ValidLength(maxLen int) error {
	if len(strings.Split(s.value, "")) > maxLen {
		return fmt.Errorf(fmt.Sprintf("Max length of value must be %d, set %d", maxLen, len(strings.Split(s.value, ""))))
	}
	return nil
}

func (s String) EncodeValues(key string, v *url.Values) error {
	if !s.HasValue() {
		return nil
	}

	v.Add(key, s.GetValue())

	return nil
}

func SetValueOrNilSqlString(nullString sql.NullString) *string {
	if nullString.Valid {
		tempValue := nullString.String
		return &tempValue
	}
	return nil
}

func SetValueOrNilString(nullString String) *string {
	if nullString.HasValue() {
		tempValue := nullString.GetValue()
		return &tempValue
	}
	return nil
}

func SetValueOrNilStringFromByte(nullByte []byte) *string {
	if nullByte != nil {
		tempValue := string(nullByte)
		return &tempValue
	}
	return nil
}
