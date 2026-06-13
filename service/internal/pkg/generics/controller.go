package generics

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"word/internal/pkg/interfaces"
)

func ProcessRequestJSONInJSONOut[IncomeType, OutcomeType any](
	logger interfaces.Logger,
	w http.ResponseWriter,
	r *http.Request,
	processHandler func(context.Context, IncomeType) (OutcomeType, error),
	validate func(IncomeType) error,
) {
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		handleError(w, logger, http.StatusInternalServerError, err)

		return
	}

	var entityQuery IncomeType

	err = json.Unmarshal(bodyBytes, &entityQuery)
	if err != nil {
		handleError(w, logger, http.StatusBadRequest, err)

		return
	}

	if validate != nil {
		err = validate(entityQuery)
		if err != nil {
			handleError(w, logger, http.StatusBadRequest, err)

			return
		}
	}

	ctx := r.Context()

	entity, err := processHandler(ctx, entityQuery)
	if err != nil {
		handleError(w, logger, http.StatusInternalServerError, err)

		return
	}

	entityJSONBytes, err := json.Marshal(entity)
	if err != nil {
		handleError(w, logger, http.StatusInternalServerError, err)

		return
	}

	w.Header().Set("Content-Type", "application/json")

	_, err = w.Write(entityJSONBytes)
	if err != nil {
		handleError(w, logger, http.StatusInternalServerError, err)
	}
}

func ProcessRequestJSONInErrorOut[IncomeType any](
	logger interfaces.Logger,
	w http.ResponseWriter,
	r *http.Request,
	processHandler func(context.Context, IncomeType) error,
	validate func(IncomeType) error,
) {
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		handleError(w, logger, http.StatusInternalServerError, err)

		return
	}

	var entityQuery IncomeType

	err = json.Unmarshal(bodyBytes, &entityQuery)
	if err != nil {
		handleError(w, logger, http.StatusBadRequest, err)

		return
	}

	if validate != nil {
		err = validate(entityQuery)
		if err != nil {
			handleError(w, logger, http.StatusBadRequest, err)

			return
		}
	}

	ctx := r.Context()

	err = processHandler(ctx, entityQuery)
	if err != nil {
		handleError(w, logger, http.StatusInternalServerError, err)

		return
	}
}

func ProcessRequestJSONInBytesOut[IncomeType any](
	logger interfaces.Logger,
	w http.ResponseWriter,
	r *http.Request,
	processHandler func(context.Context, IncomeType) ([]byte, map[string]string, error),
	validate func(IncomeType) error,
) {
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		handleError(w, logger, http.StatusInternalServerError, err)

		return
	}

	var entityQuery IncomeType

	err = json.Unmarshal(bodyBytes, &entityQuery)
	if err != nil {
		handleError(w, logger, http.StatusBadRequest, err)

		return
	}

	if validate != nil {
		err = validate(entityQuery)
		if err != nil {
			handleError(w, logger, http.StatusBadRequest, err)

			return
		}
	}

	ctx := r.Context()

	entityBytes, headers, err := processHandler(ctx, entityQuery)
	if err != nil {
		handleError(w, logger, http.StatusInternalServerError, err)

		return
	}

	for key, value := range headers {
		w.Header().Set(key, value)
	}

	_, err = w.Write(entityBytes)
	if err != nil {
		handleError(w, logger, http.StatusInternalServerError, err)

		return
	}
}

type apiError struct {
	Message string `json:"message"`
}

func writeErrorToResponse(w http.ResponseWriter, logger interfaces.Logger, err error) {
	response := apiError{Message: err.Error()}

	w.Header().Set("Content-Type", "application/json")
	if writeErr := json.NewEncoder(w).Encode(response); writeErr != nil {
		logger.WriteError(fmt.Sprintf("failed to write error to response: %v", writeErr), "writeErrorToResponse")
	}
}

func handleError(w http.ResponseWriter, logger interfaces.Logger, statusCode int, err error) {
	w.WriteHeader(statusCode)

	logger.WriteError(fmt.Sprintf("HTTP %d: %v", statusCode, err), "handleError")

	writeErrorToResponse(w, logger, err)
}
