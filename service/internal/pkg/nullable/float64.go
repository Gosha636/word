package nullable

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"reflect"
	"strconv"
)

type Float64 struct {
	value    float64
	hasValue bool
}

func NewFloat64(f float64, hasValue bool) Float64 {
	return Float64{
		value:    f,
		hasValue: hasValue,
	}
}

func Float64From(f float64) Float64 {
	return NewFloat64(f, true)
}

func Float64sFromPtr(f *float64) Float64 {
	if f == nil {
		return NewFloat64(0, false)
	}
	return NewFloat64(*f, true)
}

func (f *Float64) Equal(n2 Float64) bool {
	if f.HasValue() == false && n2.HasValue() == false {
		return true
	}

	if f.HasValue() == false || n2.HasValue() == false {
		return false
	}

	return f.GetValue() == n2.GetValue()
}

func (f *Float64) SetFromDto(sqlInt64 sql.NullFloat64) {
	(*f).hasValue = sqlInt64.Valid
	(*f).value = sqlInt64.Float64
}

func NewFloat64FromDto(sqlFloat64 sql.NullFloat64) Float64 {
	return Float64{value: sqlFloat64.Float64, hasValue: sqlFloat64.Valid}
}

func (f Float64) GetValue() float64 {
	if !f.hasValue {
		return 0
	}
	return f.value
}

func (f *Float64) UnmarshalJSON(data []byte) error {
	var err error
	var value interface{}
	if err = json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch tempValue := value.(type) {
	case float64:
		f.value = float64(tempValue)
	case string:
		str := string(tempValue)
		if len(str) == 0 {
			return fmt.Errorf(jsonUnmarshalErrorFloat32, str)
		}
		f.value, err = strconv.ParseFloat(str, 64)
	case nil:
		f.hasValue = false
		return nil
	default:
		err = fmt.Errorf(jsonUnmarshalErrorFloat64, reflect.TypeOf(value).Name())
	}
	f.hasValue = err == nil
	return err
}

func (f *Float64) UnmarshalText(text []byte) error {
	str := string(text)
	if str == "null" || str == "" {
		f.hasValue = false
		return nil
	}
	var err error
	f.value, err = strconv.ParseFloat(string(text), 64)
	f.hasValue = err == nil
	return err
}

func (f Float64) MarshalJSON() ([]byte, error) {
	if !f.hasValue {
		return []byte("null"), nil
	}
	if math.IsInf(f.value, 0) || math.IsNaN(f.value) {
		return nil, &json.UnsupportedValueError{
			Value: reflect.ValueOf(f.value),
			Str:   strconv.FormatFloat(f.value, 'g', -1, 64),
		}
	}
	return []byte(strconv.FormatFloat(f.value, 'f', -1, 64)), nil
}

func (f Float64) MarshalText() ([]byte, error) {
	if !f.hasValue {
		return []byte{}, nil
	}
	return []byte(strconv.FormatFloat(f.value, 'f', -1, 64)), nil
}

func (f *Float64) SetValue(n float64) {
	f.value = n
	f.hasValue = true
}

func (f Float64) Ptr() *float64 {
	if !f.hasValue {
		return nil
	}
	return &f.value
}

func (f Float64) HasValue() bool {
	return f.hasValue
}

func (f Float64) CheckNegative() error {
	if f.value < 0 {
		return fmt.Errorf("value:%f must be > 0", f.value)
	}
	return nil
}

func (f Float64) EncodeValues(key string, v *url.Values) error {
	if !f.HasValue() {
		return nil
	}

	value := f.GetValue()

	valueString := fmt.Sprint(value)

	v.Add(key, valueString)

	return nil
}

func SetValueOrNilSqlFloat64(nullFloat64 sql.NullFloat64) *float64 {
	if nullFloat64.Valid {
		tempValue := nullFloat64.Float64
		return &tempValue
	}
	return nil
}

func SetValueOrNilFloat64(nullFloat64 Float64) *float64 {
	if nullFloat64.HasValue() {
		tempValue := nullFloat64.GetValue()
		return &tempValue
	}
	return nil
}
