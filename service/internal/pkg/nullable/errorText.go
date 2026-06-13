package nullable

const (
	jsonUnmarshalErrorFloat32        = "json: cannot unmarshal %s into  value of type Float32"
	jsonUnmarshalErrorBool           = "json: cannot unmarshal %s into  value of type Bool"
	xmlUnmarshalErrorBool            = "xml: cannot unmarshal %s into  value of type nullabe.Bool"
	jsonUnmarshalErrorFloat64        = "json: cannot unmarshal %s into  value of type Float64"
	jsonUnmarshalErrorInt32          = "json: cannot unmarshal %s into  value of type Int32"
	jsonUnmarshalErrorInt64          = "json: cannot unmarshal %s into  value of type Int64"
	jsonUnmarshalErrorString         = "json: cannot unmarshal %s into  value of type String"
	jsonUnmarshalErrorTime           = "json: cannot unmarshal %v into  value of type Time"
	DateWithTimeZoneLayout           = `2006-01-02T15:04:05Z07:00`
	DateWithoutTimeZoneLayout        = `2006-01-02T15:04:05`
	DateWithoutTimeAnDTimeZoneLayout = `2006-01-02`
	uuidRegExpWithThreeDashes        = "[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}"
)
