package nullable

import (
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"reflect"
	"strconv"
)

type Float32 struct {
	value    float32
	hasValue bool
}

func NewFloat32(f float32, hasValue bool) Float32 {
	return Float32{
		value:    f,
		hasValue: hasValue,
	}
}

func Float32From(f float32) Float32 {
	return NewFloat32(f, true)
}

func Float32FromPtr(f *float32) Float32 {
	if f == nil {
		return NewFloat32(0, false)
	}
	return NewFloat32(*f, true)
}

func (f *Float32) Equal(n2 Float32) bool {
	if f.HasValue() == false && n2.HasValue() == false {
		return true
	}

	if f.HasValue() == false || n2.HasValue() == false {
		return false
	}

	return f.GetValue() == n2.GetValue()
}

func (f Float32) GetValue() float32 {
	return f.value
}

func (f *Float32) UnmarshalJSON(data []byte) error {
	var err error
	var value interface{}
	if err = json.Unmarshal(data, &value); err != nil {
		return err
	}
	switch tempValue := value.(type) {
	case float64:
		f.value = float32(tempValue)
	case float32:
		f.value = tempValue
	case string:
		str := string(tempValue)
		if len(str) == 0 {
			return fmt.Errorf(jsonUnmarshalErrorFloat32, str)
		}
		var value64 float64
		value64, err = strconv.ParseFloat(str, 64)
		if err != nil {
			return err
		}
		f.value = float32(value64)
	case nil:
		f.hasValue = false
		return nil
	default:
		err = fmt.Errorf(jsonUnmarshalErrorFloat32, reflect.TypeOf(value).Name())
	}
	f.hasValue = err == nil
	return err
}

func (f *Float32) UnmarshalText(text []byte) error {
	str := string(text)
	if str == "null" || str == "" {
		f.hasValue = false
		return nil
	}
	var err error
	value64, err := strconv.ParseFloat(string(text), 32)
	f.value = float32(value64)
	f.hasValue = err == nil
	return err
}

func (f Float32) MarshalJSON() ([]byte, error) {
	if !f.hasValue {
		return []byte("null"), nil
	}
	if math.IsInf(float64(f.value), 0) || math.IsNaN(float64(f.value)) {
		return nil, &json.UnsupportedValueError{
			Value: reflect.ValueOf(f.value),
			Str:   strconv.FormatFloat(float64(f.value), 'g', -1, 32),
		}
	}
	return []byte(strconv.FormatFloat(float64(f.value), 'f', -1, 32)), nil
}

func (f Float32) MarshalText() ([]byte, error) {
	if f.hasValue {
		return []byte(strconv.FormatFloat(float64(f.value), 'f', -1, 32)), nil
	}
	return []byte{}, nil
}

func (f *Float32) SetValue(n float32) {
	f.value = n
	f.hasValue = true
}

func (f Float32) Ptr() *float32 {
	if f.hasValue {
		return &f.value
	}
	return nil
}

func (f Float32) HasValue() bool {
	return f.hasValue
}

func (f Float32) EncodeValues(key string, v *url.Values) error {
	if !f.HasValue() {
		return nil
	}

	value := f.GetValue()

	valueString := fmt.Sprint(value)

	v.Add(key, valueString)

	return nil
}

func (f Float32) CheckNegative() error {
	if f.value < 0 {
		return fmt.Errorf("value:%f must be > 0", f.value)
	}
	return nil
}

func SetValueOrNilFloat32(nullFloat32 Float32) *float32 {
	if nullFloat32.HasValue() {
		tempValue := nullFloat32.GetValue()
		return &tempValue
	}
	return nil
}
