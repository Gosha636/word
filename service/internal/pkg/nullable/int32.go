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

type Int32 struct {
	value    int32
	hasValue bool
}

func NewInt32(i int32, hasValue bool) Int32 {
	return Int32{
		value:    i,
		hasValue: hasValue,
	}
}

func Int32From(i int32) Int32 {
	return NewInt32(i, true)
}

func Int32FromPtr(i *int32) Int32 {
	if i == nil {
		return NewInt32(0, false)
	}
	return NewInt32(*i, true)
}

func (f *Int32) Equal(n2 Int32) bool {
	if f.HasValue() == false && n2.HasValue() == false {
		return true
	}

	if f.HasValue() == false || n2.HasValue() == false {
		return false
	}

	return f.GetValue() == n2.GetValue()
}

func (i *Int32) SetFromDto(sqlInt32 sql.NullInt32) {
	(*i).hasValue = sqlInt32.Valid
	(*i).value = sqlInt32.Int32
}

func NewInt32FromDto(sqlInt32 sql.NullInt32) Int32 {
	return Int32{value: sqlInt32.Int32, hasValue: sqlInt32.Valid}
}

func (i Int32) GetValue() int32 {
	if !i.hasValue {
		return 0
	}
	return i.value
}

func (i *Int32) UnmarshalJSON(data []byte) error {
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
		valueInt64, err := strconv.ParseInt(str, 10, 32)
		if err != nil {
			return err
		}
		i.value = int32(valueInt64)
	case nil:
		i.hasValue = false
		return nil
	default:
		err = fmt.Errorf(jsonUnmarshalErrorInt32, reflect.TypeOf(value).Name())
	}
	i.hasValue = err == nil
	return err
}

func (i *Int32) UnmarshalText(text []byte) error {
	str := string(text)
	if str == "null" || str == "" {
		i.hasValue = false
		return nil
	}
	var err error
	valueInt64, err := strconv.ParseInt(str, 10, 32)
	i.value = int32(valueInt64)
	i.hasValue = err == nil
	return err
}

func (i Int32) MarshalJSON() ([]byte, error) {
	if !i.hasValue {
		return []byte("null"), nil
	}
	return []byte(strconv.FormatInt(int64(i.value), 10)), nil
}

func (i Int32) MarshalText() ([]byte, error) {
	if !i.hasValue {
		return []byte{}, nil
	}
	return []byte(strconv.FormatInt(int64(i.value), 10)), nil
}

func (i *Int32) SetValue(n int32) {
	i.value = n
	i.hasValue = true
}

func (i Int32) Ptr() *int32 {
	if !i.hasValue {
		return nil
	}
	return &i.value
}

func (i Int32) HasValue() bool {
	return i.hasValue
}

func (i Int32) CheckNegative() error {
	if i.value < 0 {
		return fmt.Errorf("value:%d must be > 0", i.value)
	}
	return nil
}

func (i Int32) ValidLength(maxLen int) error {
	if len(strings.Split(strconv.FormatInt(int64(i.value), 10), "")) > maxLen {
		return fmt.Errorf("max length of value:%d must be %d", i.value, maxLen)
	}
	return nil
}

func (i Int32) EncodeValues(key string, v *url.Values) error {
	if !i.HasValue() {
		return nil
	}

	valueInt := i.GetValue()

	valueString := fmt.Sprint(valueInt)

	v.Add(key, valueString)

	return nil
}

func SetValueOrNilSqlInt32(nullInt32 sql.NullInt32) *int32 {
	if nullInt32.Valid {
		return &nullInt32.Int32
	}
	return nil
}

func SetValueOrNilInt32(nullInt32 Int32) *int32 {
	if nullInt32.HasValue() {
		tempValue := nullInt32.GetValue()
		return &tempValue
	}
	return nil
}
