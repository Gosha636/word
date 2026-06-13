package nullable

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var InitialDate, _ = time.Parse("2006-01-02T15:04:05", "1978-01-01T00:00:00")

type Time struct {
	value    time.Time
	hasValue bool
}

func NewTime(t time.Time, hasValue bool) Time {
	return Time{
		value:    t,
		hasValue: hasValue,
	}
}

func TimeFrom(t time.Time) Time {
	return NewTime(t, true)
}

func TimeFromString(t string) (Time, error) {
	time, err := convertTime([]byte(t))
	if err != nil {
		return Time{}, err
	}
	return TimeFrom(time), nil
}

func TimeFromPtr(t *time.Time) Time {
	if t == nil {
		return NewTime(time.Time{}, false)
	}
	return NewTime(*t, true)
}

func (f *Time) Equal(n2 Time) bool {
	if f.HasValue() == false && n2.HasValue() == false {
		return true
	}

	if f.HasValue() == false || n2.HasValue() == false {
		return false
	}

	return f.GetValue() == n2.GetValue()
}

func (t *Time) SetFromDto(sqlTime sql.NullTime) {
	(*t).hasValue = sqlTime.Valid
	(*t).value = sqlTime.Time
}

func NewTimeFromDto(sqlTime sql.NullTime) Time {
	return Time{value: sqlTime.Time, hasValue: sqlTime.Valid}
}

func (t Time) GetValue() time.Time {
	return t.value
}

func (t Time) MarshalJSON() ([]byte, error) {
	if !t.hasValue {
		return []byte("null"), nil
	}
	return t.value.MarshalJSON()
}

func convertTime(valueField []byte) (time.Time, error) {
	timeString := strings.TrimSuffix(strings.TrimPrefix(string(valueField), `"`), `"`)
	value, err := time.Parse(DateWithTimeZoneLayout, timeString)
	if err == nil {
		return value, nil
	}
	value, err = time.Parse(DateWithoutTimeZoneLayout, timeString)
	if err == nil {
		return value, nil
	}
	value, err = time.Parse(DateWithoutTimeAnDTimeZoneLayout, timeString)
	if err == nil {
		return value, nil
	}
	timeUnix, errConvert := strconv.Atoi(timeString)
	if errConvert == nil {
		value = time.Unix(int64(timeUnix), 0)
		return value, nil
	}
	return value, fmt.Errorf("unsupported time format. ")
}

func (t *Time) UnmarshalJSON(data []byte) error {
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch typedValue := v.(type) {
	case string:
		if typedValue == "null" {
			return nil
		}
		value, err := convertTime(data)
		if err == nil {
			t.value = value
			t.hasValue = true
			return nil
		}
		return fmt.Errorf(fmt.Sprintf(jsonUnmarshalErrorTime, v) + " " + err.Error())
	case time.Time:
		t.value = typedValue
		t.hasValue = true
		return nil
	case nil:
		return nil
	default:
		return fmt.Errorf(jsonUnmarshalErrorTime, v)
	}
}

func (t Time) MarshalText() ([]byte, error) {
	if t.hasValue {
		return t.value.MarshalText()
	}
	return []byte("null"), nil
}

func (t *Time) UnmarshalText(text []byte) error {
	str := string(text)
	if str == "" {
		return nil
	}
	if str == "null" {
		t.hasValue = false
		return nil
	}
	if err := t.value.UnmarshalText(text); err != nil {
		return err
	}
	t.hasValue = true
	return nil
}

func (t Time) HasValue() bool {
	return t.hasValue
}

func (t *Time) SetValue(v time.Time) {
	t.value = v
	t.hasValue = true
}

func (t Time) Ptr() *time.Time {
	if t.hasValue {
		return &t.value
	}
	return nil
}

func (t Time) ToString() string {
	valueFull := t.value.String()
	values := strings.Fields(valueFull)
	return values[0] + " " + values[1]
}

func (t Time) ValidateMsSql() error {
	timeStringMsSQL := "1753-01-01T00:00:00"
	timeMsSQL, err := time.Parse("2006-01-02T15:04:05", timeStringMsSQL)
	if err != nil {
		return fmt.Errorf("Time must be after 1753-01-01 00:00:00")
	}
	if t.GetValue().After(timeMsSQL) {
		return nil
	}
	return fmt.Errorf("Time must be after 1753-01-01 00:00:00")
}

func (t Time) EncodeValues(key string, v *url.Values) error {
	if !t.HasValue() {
		return nil
	}

	value := t.GetValue()

	format := "02.01.2006" // Возможно надо сделать конфигурируемым

	valueString := value.Format(format)

	v.Add(key, valueString)

	return nil
}

func SetValueOrNilSqlTime(nullTime sql.NullTime) *time.Time {
	if nullTime.Valid {
		return &nullTime.Time
	}
	return nil
}

func SetValueOrNilTime(nullTime Time) *time.Time {
	if nullTime.HasValue() {
		tempValue := nullTime.GetValue()
		return &tempValue
	}
	return nil
}
