package nullable

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"reflect"
	"strconv"
	"strings"
)

type Int64 struct {
	value    int64
	hasValue bool
}

func NewInt64(i int64, hasValue bool) Int64 {
	return Int64{
		value:    i,
		hasValue: hasValue,
	}
}

func Int64From(i int64) Int64 {
	return NewInt64(i, true)
}

func Int64FromPtr(i *int64) Int64 {
	if i == nil {
		return NewInt64(0, false)
	}
	return NewInt64(*i, true)
}

func (f *Int64) Equal(n2 Int64) bool {
	if f.HasValue() == false && n2.HasValue() == false {
		return true
	}

	if f.HasValue() == false || n2.HasValue() == false {
		return false
	}

	return f.GetValue() == n2.GetValue()
}

func (i *Int64) SetFromDto(sqlInt64 sql.NullInt64) {
	(*i).hasValue = sqlInt64.Valid
	(*i).value = sqlInt64.Int64
}

func NewInt64FromDto(sqlInt64 sql.NullInt64) Int64 {
	return Int64{value: sqlInt64.Int64, hasValue: sqlInt64.Valid}
}

func (i Int64) GetValue() int64 {
	if !i.hasValue {
		return 0
	}
	return i.value
}

func (i *Int64) UnmarshalJSON(data []byte) error {
	var err error
	var value interface{}
	if err = json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch tempValue := value.(type) {
	case float64:
		err = json.Unmarshal(data, &i.value)
	case string:
		str := string(tempValue)
		if len(str) == 0 {
			i.hasValue = false
			return nil
		}
		i.value, err = strconv.ParseInt(str, 10, 64)
	case nil:
		i.hasValue = false
		return nil
	default:
		err = fmt.Errorf(jsonUnmarshalErrorInt64, reflect.TypeOf(value).Name())
	}
	i.hasValue = err == nil
	return err
}

func (i *Int64) UnmarshalText(text []byte) error {
	str := string(text)
	if str == "null" || str == "" {
		i.hasValue = false
		return nil
	}
	var err error
	i.value, err = strconv.ParseInt(string(text), 10, 64)
	i.hasValue = err == nil
	return err
}

func (i Int64) MarshalJSON() ([]byte, error) {
	if !i.hasValue {
		return []byte("null"), nil
	}
	return []byte(strconv.FormatInt(i.value, 10)), nil
}

func (i Int64) MarshalText() ([]byte, error) {
	if !i.hasValue {
		return []byte{}, nil
	}
	return []byte(strconv.FormatInt(i.value, 10)), nil
}

func (i *Int64) SetValue(n int64) {
	i.value = n
	i.hasValue = true
}

func (i Int64) Ptr() *int64 {
	if !i.hasValue {
		return nil
	}
	return &i.value
}

func (i Int64) HasValue() bool {
	return i.hasValue
}

func (i Int64) CheckNegative() error {
	if i.value < 0 {
		return fmt.Errorf("value:%d must be > 0", i.value)
	}
	return nil
}

func (i Int64) ValidLength(maxLen int) error {
	if len(strings.Split(strconv.FormatInt(i.value, 10), "")) > maxLen {
		return fmt.Errorf("max length of value:%d must be %d", i.value, maxLen)
	}
	return nil
}

func (i Int64) EncodeValues(key string, v *url.Values) error {
	if !i.HasValue() {
		return nil
	}

	valueInt := i.GetValue()

	valueString := strconv.FormatInt(valueInt, 10)

	v.Add(key, valueString)

	return nil
}

func SetValueOrNilSqlInt64(nullInt64 sql.NullInt64) *int64 {
	if nullInt64.Valid {
		tempValue := nullInt64.Int64
		return &tempValue
	}
	return nil
}

func SetValueOrNilInt64(nullInt64 Int64) *int64 {
	if nullInt64.HasValue() {
		tempValue := nullInt64.GetValue()
		return &tempValue
	}
	return nil
}
