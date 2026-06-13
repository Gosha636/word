package repohelpers

import (
	"database/sql"
	"fmt"
	"log"
	"reflect"
	"strings"
	"word/internal/pkg/decimal"
	"word/internal/pkg/nullable"
	"word/internal/pkg/sqlrequest"

	sq "github.com/Masterminds/squirrel"
)

const (
	mssql      = "mssql"
	postgres   = "postgres"
	clickhouse = "clickhouse"
	mongo      = "mongo"
)

// connectionString := repohelpers.GetConnectionString(cfg.Type, cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name).
func GetConnectionString(_type, host, port, user, password, name string) (connectionString string) {
	switch _type {
	case mssql:
		if strings.Contains(host, "\\") {
			connectionString = fmt.Sprintf("server=%s;user id=%s;password=%s;database=%s",
				host, user, password, name)
		} else {
			connectionString = fmt.Sprintf("server=%s;port=%s;user id=%s;password=%s;database=%s",
				host, port, user, password, name)
		}

		return connectionString
	case postgres:
		return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=%s",
			host, port, user, password, name, "Europe/Moscow")
	case clickhouse:
		//nolint:nosprintfhostport // sic
		return fmt.Sprintf(
			"http://%s:%s@%s:%s/%s",
			user,
			password,
			host,
			port,
			name,
		)
	case mongo:
		return fmt.Sprintf(
			"mongodb://%s:%s@%s/%s",
			user,
			password,
			host,
			name,
		)
	default:
		log.Fatal("Неверный тип БД")
	}

	return connectionString
}

func CreateQueryBuilder(repoType, repoName string) (queryBuilder *sqlrequest.QueryBuilder) {
	switch repoType {
	case mssql:
		queryBuilder = sqlrequest.MsSqlBuilder()
	case postgres:
		queryBuilder = sqlrequest.PgSqlBuilder()
	default:
		// Невозможно т.к. будет log.Fatal при инициализации
		return queryBuilder
	}

	queryBuilder = queryBuilder.
		SetDbName(repoName).
		SetSelect()

	return queryBuilder
}

func Escape(value interface{}) interface{} {
	switch typedValue := value.(type) {
	case string:
		return escape(typedValue)
	case nullable.String:
		if typedValue.HasValue() {
			typedValue.SetValue(escape(typedValue.GetValue()))

			return typedValue
		}
	}

	return value
}

func escape(str string) string {
	return strings.ReplaceAll(str, "'", "''")
}

//nolint:cyclop,revive // возможно deprecated
func DtoToEntity(dto, entity interface{}) (err error) {
	dtoValue := reflect.ValueOf(dto)
	entityValue := reflect.ValueOf(entity)

	if dtoValue.Type().Kind() != reflect.Struct {
		panic("dto - не структура")
	}

	if entityValue.Type().Kind() != reflect.Ptr || entityValue.IsNil() {
		panic("entity - передано не по указателю")
	}

	if entityValue.Elem().Type().Kind() != reflect.Struct {
		panic("entity - не структура")
	}

	numFieldsDto := dtoValue.Type().NumField()
	numFieldsEntity := entityValue.Type().Elem().NumField()

	if numFieldsDto != numFieldsEntity {
		panic("У структур разное число полей")
	}

	for i := 0; i < numFieldsDto; i++ {
		// Проверяем соответствие имени и типа поля dto и entity
		dtoCurrentField := dtoValue.Type().Field(i)

		entityCurrentField, ok := entityValue.Elem().Type().FieldByName(dtoCurrentField.Name)
		if !ok {
			return fmt.Errorf("нет поля: [%s] в entity", dtoCurrentField.Name)
		}

		if convertTypeName(dtoCurrentField.Type.String()) != entityCurrentField.Type.String() {
			return fmt.Errorf("не соответствуют типы для поля: [%s] между dto и entity структурами", dtoCurrentField.Name)
		}

		// Копируем значение
		var refValue reflect.Value

		switch value := dtoValue.Field(i).Interface().(type) {
		case sql.NullString:
			refValue = reflect.ValueOf(value.String)
		case sql.NullInt32:
			refValue = reflect.ValueOf(value.Int32)
		case sql.NullInt64:
			refValue = reflect.ValueOf(value.Int64)
		case sql.NullFloat64:
			refValue = reflect.ValueOf(value.Float64)
		case sql.NullTime:
			refValue = reflect.ValueOf(value.Time)
		case sql.NullBool:
			refValue = reflect.ValueOf(value.Bool)
		case decimal.NullDecimal:
			refValue = reflect.ValueOf(value.Decimal)
		}

		entityValue.Elem().Field(i).Set(refValue)
	}

	return nil
}

func convertTypeName(dtoName string) (businessName string) {
	switch dtoName {
	case "sql.NullString":
		return "string"
	case "sql.NullInt32":
		return "int32"
	case "sql.NullInt64":
		return "int64"
	case "sql.NullFloat64":
		return "float64"
	case "sql.NullTime":
		return "time.Time"
	case "sql.NullBool":
		return "bool"
	case "decimal.NullDecimal":
		return "decimal.Decimal"
	default:
		return "Неизвестный тип"
	}
}

func ArrayToSQLFormat[T any](arr []T) string {
	return fmt.Sprintf("{%s}", strings.Trim(strings.Join(strings.Fields(fmt.Sprint(arr)), ","), "[]"))
}

func AddFunctionCall(psql sq.StatementBuilderType, functionName, functionArgument string) sq.SelectBuilder {
	var stored string

	if functionArgument == "" {
		stored = fmt.Sprintf(`%s()`, functionName) //nolint:perfsprint // for consistency with string below
	} else {
		stored = fmt.Sprintf(`%s('%s')`, functionName, functionArgument)
	}

	builder := psql.Select("*").From(stored)

	return builder
}
