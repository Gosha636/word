package sqlrequest

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
	"word/internal/pkg/decimal"
	"word/internal/pkg/nullable"
)

func getValueAndPatternForDbQuery(dbType string, value interface{}) (interface{}, string) {
	if value == nil {
		return `NULL`, "%v"
	}
	typeTemplate := "%v"
	newValue := value
	switch val := value.(type) {
	case string:
		val = escape(val)
		newValue, typeTemplate = validateNullString(val)
	case int, int32, int64:
		typeTemplate = "%d"
	case float32, float64:
		typeTemplate = "%f"
	case []byte:
		if val == nil {
			newValue, typeTemplate = `NULL`, "%v"
		} else {
			newValue, typeTemplate = fmt.Sprintf("0x%x", val), "%v"
		}

	case bool:
		if dbType == MSSQL {
			newValue, typeTemplate = convertBoolToInt(val)
		}
	case nullable.String:
		if val.HasValue() {
			val.SetValue(escape(val.GetValue()))
			newValue, typeTemplate = validateNullString(val.GetValue())
		} else {
			newValue, typeTemplate = `NULL`, "%v"
		}
	case nullable.Int32:
		if val.HasValue() {
			newValue, typeTemplate = val.GetValue(), "%d"
		} else {
			newValue, typeTemplate = `NULL`, "%v"
		}
	case nullable.Int64:
		if val.HasValue() {
			newValue, typeTemplate = val.GetValue(), "%d"
		} else {
			newValue, typeTemplate = `NULL`, "%v"
		}
	case nullable.Float32:
		if val.HasValue() {
			newValue, typeTemplate = val.GetValue(), "%f"
		} else {
			newValue, typeTemplate = `NULL`, "%v"
		}
	case nullable.Float64:
		if val.HasValue() {
			newValue, typeTemplate = val.GetValue(), "%f"
		} else {
			newValue, typeTemplate = `NULL`, "%v"
		}
	case nullable.Time:
		if val.HasValue() {
			newValue, typeTemplate = val.ToString()[:19], "'%s'"
		} else {
			newValue, typeTemplate = `NULL`, "%v"
		}
	case nullable.Bool:
		if val.HasValue() {
			if dbType == MSSQL {
				newValue, typeTemplate = convertBoolToInt(val.GetValue())
			} else {
				newValue, typeTemplate = val.GetValue(), "%t"
			}
		} else {
			newValue, typeTemplate = `NULL`, "%v"
		}
	case sql.NullString:
		if val.Valid {
			val.String = escape(val.String)
			newValue, typeTemplate = validateNullString(val.String)
		} else {
			newValue, typeTemplate = `NULL`, "%v"
		}
	case sql.NullBool:
		if val.Valid {
			if dbType == MSSQL {
				newValue, typeTemplate = convertBoolToInt(val.Bool)
			} else {
				newValue, typeTemplate = val.Bool, "%t"
			}
		} else {
			newValue, typeTemplate = `NULL`, "%v"
		}
	case sql.NullInt64:
		if val.Valid {
			newValue, typeTemplate = val.Int64, "%d"
		} else {
			newValue, typeTemplate = `NULL`, "%v"
		}
	case sql.NullFloat64:
		if val.Valid {
			newValue, typeTemplate = val.Float64, "%f"
		} else {
			newValue, typeTemplate = `NULL`, "%v"
		}
	case decimal.Decimal:
		newValue, typeTemplate = val, "%v"
	case decimal.NullDecimal:
		if val.Valid {
			newValue, typeTemplate = val.Decimal, "%v"
		} else {
			newValue, typeTemplate = `NULL`, "%v"
		}
	case time.Time:
		newValue, typeTemplate = val.String()[:19], "'%s'"
	default:
		newValue, typeTemplate = val, "%v"
	}
	return newValue, typeTemplate
}

func validateNullString(value string) (string, string) {
	if value == "null" {
		return `NULL`, "%v"
	}
	return value, "'%s'"
}

func convertBoolToInt(value bool) (int, string) {
	if value {
		return 1, "%d"
	}
	return 0, "%d"
}

func convertColumnsToRows(cols []Column) []Row {
	rows := make([]Row, len(cols[0]))
	for i := 0; i < len(rows); i++ {
		rows[i] = make([]interface{}, len(cols))
	}
	for i, col := range cols {
		for j, value := range col {
			rows[j][i] = value
		}
	}
	return rows
}

func escape(str string) string {
	return strings.ReplaceAll(str, "'", "''")
}
