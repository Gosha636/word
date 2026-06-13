package api_controller

import (
	"net/http"
	"word/internal/pkg/generics"
)

func (ctr Controller) InsertWordsFreq(w http.ResponseWriter, r *http.Request) {
	generics.ProcessRequestJSONInErrorOut(ctr.logger, w, r, ctr.service.InsertWordsFreq, nil)

}

func (ctr Controller) GetWordsFromText(w http.ResponseWriter, r *http.Request) {
	generics.ProcessRequestJSONInJSONOut(ctr.logger, w, r, ctr.service.GetWordsFromText, nil)
}

func (ctr Controller) GetWordsFromTextParametersByProgress(w http.ResponseWriter, r *http.Request) {
	generics.ProcessRequestJSONInJSONOut(ctr.logger, w, r, ctr.service.GetWordsFromTextParametersByProgress, nil)
}
