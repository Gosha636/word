package sqlrequest

import (
	"fmt"
	"strings"
)

const (
	MSSQL = "MSSQL"
	PGSQL = "PGSQL"
)

type Row []interface{}
type Column []interface{}

type Parameter struct {
	fieldName string
	value     interface{}
}

type Parameters struct {
	parameters []Parameter
	tvps       []TvpType
	tvpsV2     []TvpType
}

type QueryBuilder struct {
	params        Parameters
	dbType        string
	execPhrase    string
	mssqlDbName   string
	procedureName string
	tvpDeclare    strings.Builder
	parameters    strings.Builder
}

func MsSqlBuilder() *QueryBuilder {
	return &QueryBuilder{dbType: MSSQL}
}

func PgSqlBuilder() *QueryBuilder {
	return &QueryBuilder{dbType: PGSQL}
}

func (qb *QueryBuilder) SetDbName(name string) *QueryBuilder {
	if qb.dbType == MSSQL {
		qb.mssqlDbName = "USE " + name + ";\n"
	}
	return qb
}

func (qb *QueryBuilder) SetSelect() *QueryBuilder {
	switch qb.dbType {
	case MSSQL:
		qb.execPhrase = "EXEC"
	case PGSQL:
		qb.execPhrase = "SELECT * FROM"
	}
	return qb
}

func (qb *QueryBuilder) ForProcedure(proc string) *QueryBuilder {
	qb.procedureName = proc
	return qb
}

func (qb *QueryBuilder) AddParameter(fieldName string, value interface{}) *QueryBuilder {
	qb.params.parameters = append(qb.params.parameters, Parameter{fieldName: fieldName, value: value})
	return qb
}

func (qb *QueryBuilder) AddTvp(tvp TvpType) *QueryBuilder {
	qb.params.tvpsV2 = append(qb.params.tvpsV2, tvp)
	return qb
}

func (qb *QueryBuilder) AddParameterTVP(tvp TvpType) *QueryBuilder {
	qb.params.tvps = append(qb.params.tvps, tvp)
	return qb
}

func (qb *QueryBuilder) Build() string {
	qb.appendTvpString()
	qb.appendTvpStringV2()
	qb.appendParametersString()
	var pattern string
	switch qb.dbType {
	case MSSQL:
		pattern = "%s%s%s %s%s;"
	case PGSQL:
		pattern = "%s%s%s %s(%s);"
	}
	return fmt.Sprintf(
		pattern,
		qb.mssqlDbName,
		qb.tvpDeclare.String(),
		qb.execPhrase,
		qb.procedureName,
		qb.parameters.String(),
	)
}

func (qb *QueryBuilder) appendTvpString() {
	for _, tvp := range qb.params.tvps {
		fmt.Fprintf(&qb.tvpDeclare, "DECLARE @%s %s;\n", tvp.declareName, tvp.tableType)
		if len(tvp.fields) > 0 {
			fmt.Fprintf(&qb.tvpDeclare, "INSERT INTO @%s%s\n", tvp.declareName, getFieldsString(tvp.fields, true))
			fmt.Fprintf(&qb.tvpDeclare, "VALUES%s;\n", getValuesString(qb.dbType, tvp.rows))
		}
		qb.buildParametersString(true, "", tvp.declareName, tvp.declareName)
	}
}

func (qb *QueryBuilder) appendTvpStringV2() {
	for _, tvp := range qb.params.tvpsV2 {
		fmt.Fprintf(&qb.tvpDeclare, "DECLARE @%s %s;\n", tvp.declareName, tvp.tableType)
		if len(tvp.tvpParams) > 0 {
			var fields []string
			var columns []Column
			for _, value := range tvp.tvpParams {
				fields = append(fields, value.name)
				columns = append(columns, value.values)
			}

			fmt.Fprintf(&qb.tvpDeclare, "INSERT @%s%s\n", tvp.declareName, getFieldsString(fields, true))
			fmt.Fprintf(&qb.tvpDeclare, "SELECT %s\nFROM\n(\n", getFieldsString(fields, false))
			fmt.Fprintf(&qb.tvpDeclare, "VALUES%s\n)tempTable\n%s;\n", getValuesString(qb.dbType, convertColumnsToRows(columns)), getFieldsString(fields, true))
		}
		qb.buildParametersString(true, "", tvp.declareName, tvp.declareName)
	}
}

func (qb *QueryBuilder) appendParametersString() {
	for _, parameter := range qb.params.parameters {
		value, valueTemplate := getValueAndPatternForDbQuery(qb.dbType, parameter.value)
		qb.buildParametersString(false, valueTemplate, parameter.fieldName, value)
	}
}

func getFieldsString(fields []string, needBrackets bool) string {
	if len(fields) == 0 {
		return ""
	}
	var fieldsString strings.Builder
	for _, field := range fields {
		var fieldString strings.Builder
		if fieldsString.Len() != 0 {
			fmt.Fprintf(&fieldString, "%s", ",")
		}
		fmt.Fprintf(&fieldString, "%s", field)
		fmt.Fprintf(&fieldsString, "%s", fieldString.String())
	}

	if needBrackets {
		return fmt.Sprintf("(%s)", fieldsString.String())
	}

	return fieldsString.String()
}

func getValuesString(dbType string, rows []Row) string {
	var valueString strings.Builder
	for i, row := range rows {
		var stringValueBuilder strings.Builder
		if i > 0 {
			fmt.Fprintf(&stringValueBuilder, "%s", ",")
		}
		fmt.Fprintf(&stringValueBuilder, "%s", "\n(")
		for j, value := range row {
			if j > 0 {
				fmt.Fprintf(&stringValueBuilder, "%s", ", ")
			}
			resultValue, valueType := getValueAndPatternForDbQuery(dbType, value)
			fmt.Fprintf(&stringValueBuilder, valueType, resultValue)
		}
		fmt.Fprintf(&stringValueBuilder, "%s", ")")
		fmt.Fprintf(&valueString, "%s", stringValueBuilder.String())
	}
	return valueString.String()
}

func (qb *QueryBuilder) buildParametersString(isTvp bool, valueTemplate, destination string, value interface{}) {
	var parameterTemplate string
	switch qb.dbType {
	case MSSQL:
		var template string
		if isTvp {
			template = "\n@%s = @%s"
		} else {
			template = "\n@%s = "
		}
		parameterTemplate = fmt.Sprintf(template+valueTemplate, destination, value)
	case PGSQL:
		var template = "%s:="
		parameterTemplate = fmt.Sprintf(template+valueTemplate, destination, value)
	}

	if len(qb.parameters.String()) != 0 {
		fmt.Fprintf(&qb.parameters, "%s", ","+parameterTemplate)
		return
	}
	fmt.Fprintf(&qb.parameters, "%s", parameterTemplate)
}
