package sqlrequest

import "sort"

type TvpType struct {
	declareName string
	tableType   string
	fields      []string
	rows        []Row
	tvpParams   []TvpParameter
}

type TvpParameter struct {
	name   string
	values []interface{}
}

func Tvp(declareName string, tableType string) *TvpType {
	return &TvpType{declareName: declareName, tableType: tableType, tvpParams: []TvpParameter{}}
}

func (tvp *TvpType) AddValueForField(name string, value interface{}) {
	tvp.addTvpParameter(TvpParameter{name: name, values: []interface{}{value}})
}

func (tvp *TvpType) AddTvpRow(values ...interface{}) *TvpType {
	var row Row
	for _, value := range values {
		row = append(row, value)
	}
	tvp.rows = append(tvp.rows, row)
	return tvp
}

func (tvp *TvpType) AddTvpFieldNames(fields ...string) *TvpType {
	tvp.fields = append(tvp.fields, fields...)
	return tvp
}

func (tvp *TvpType) BuildTvp() TvpType {
	return *tvp
}

func (tvp *TvpType) addTvpParameter(tvpParam TvpParameter) {
	tvpParams := insertSort(tvp.tvpParams, tvpParam)
	tvp.tvpParams = tvpParams
}

func insertSort(tvpParams []TvpParameter, tvpParam TvpParameter) []TvpParameter {
	index := sort.Search(len(tvpParams), func(i int) bool {
		return tvpParams[i].name > tvpParam.name
	})

	if index > 0 {
		if tvpParams[index-1].name == tvpParam.name {
			values := tvpParams[index-1].values
			valuesForInsert := tvpParam.values
			values = append(values, valuesForInsert...)
			tvpParams[index-1].values = values
			return tvpParams
		}
	}

	tvpParams = append(tvpParams, TvpParameter{})
	copy(tvpParams[index+1:], tvpParams[index:])
	tvpParams[index] = tvpParam
	return tvpParams
}
