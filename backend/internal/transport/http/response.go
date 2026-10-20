package httpapi

import (
	"encoding/json"
	"net/http"
)

type meta struct {
	RequestID string `json:"request_id"`
}

type successEnvelope struct {
	Data any  `json:"data"`
	Meta meta `json:"meta"`
}

type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details"`
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
	Meta  meta      `json:"meta"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteData пишет успешный ответ: { data, meta: { request_id } }.
func WriteData(w http.ResponseWriter, r *http.Request, status int, data any) {
	writeJSON(w, status, successEnvelope{Data: data, Meta: meta{RequestID: RequestIDFrom(r.Context())}})
}

// WriteError пишет ответ с ошибкой: { error: { code, message, details }, meta: { request_id } }.
func WriteError(w http.ResponseWriter, r *http.Request, status int, code, message string, details map[string]string) {
	if details == nil {
		details = map[string]string{}
	}
	writeJSON(w, status, errorEnvelope{
		Error: errorBody{Code: code, Message: message, Details: details},
		Meta:  meta{RequestID: RequestIDFrom(r.Context())},
	})
}
