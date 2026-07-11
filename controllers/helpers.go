package controllers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/yta-ux/gerenciamento-loja/model"
)

type ErrorResponse struct {
	Error string `json:"error" example:"mensagem descritiva do erro"`
}

type MessageResponse struct {
	Message string `json:"message" example:"operação realizada com sucesso"`
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(payload)
}

func respondWithError(w http.ResponseWriter, code int, msg string) {
	respondWithJSON(w, code, map[string] string{
		"error": msg,
	})
}

func mapErrorToHTTPStatus(err error) int {
	if errors.Is(err, model.ErrClientNotFound) ||
		errors.Is(err, model.ErrProductNotFound) ||
		errors.Is(err, model.ErrOrderNotFound) {
		return http.StatusNotFound
	}
	if errors.Is(err, model.ErrEmailAlreadyExists) ||
		errors.Is(err, model.ErrInsufficientStock) {
		return http.StatusConflict
	}
	if errors.Is(err, model.ErrInvalidQuantity) ||
		errors.Is(err, model.ErrEmptyOrder) ||
		errors.Is(err, model.ErrInvalidStatusTransition) {
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}

func parsePagination(r *http.Request) (int, int) {
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}
	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}
	return limit, offset
}