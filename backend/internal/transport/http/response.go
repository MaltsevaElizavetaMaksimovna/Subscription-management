package httpapi

import (
	"encoding/json"
	"net/http"
)

type meta struct {
	RequestID string `json:"request_id" example:"b7e2c4a0-1f3d-4e5a-8c9b-0d1e2f3a4b5c"` // то же значение приходит в заголовке X-Request-Id
} // @name Meta

type successEnvelope struct {
	Data any  `json:"data"` // полезная нагрузка; тип зависит от эндпоинта
	Meta meta `json:"meta"`
} // @name SuccessEnvelope

type errorBody struct {
	Code    string            `json:"code" enums:"VALIDATION_ERROR,UNAUTHORIZED,TOKEN_EXPIRED,INVALID_CREDENTIALS,INVALID_REFRESH_TOKEN,SESSION_REVOKED,SESSION_EXPIRED,EMAIL_TAKEN,FORBIDDEN,NOT_FOUND,CARD_NOT_FOUND,TRANSACTION_NOT_FOUND,SUBSCRIPTION_NOT_FOUND,INVALID_STATE_TRANSITION,SUBSCRIPTION_EXISTS,CONFLICT,FILE_TOO_LARGE,UNSUPPORTED_FILE_TYPE,METHOD_NOT_ALLOWED,RATE_LIMITED,SERVICE_BUSY,INTERNAL" example:"VALIDATION_ERROR"` // машинно-читаемый код ошибки
	Message string            `json:"message" example:"Ошибка валидации данных"`                                                                                                                                                                                                                                                                                                                                                                  // текст для пользователя
	Details map[string]string `json:"details"`                                                                                                                                                                                                                                                                                                                                                                                                    // для VALIDATION_ERROR: имя поля → сообщение; в остальных случаях пустой объект
} // @name ErrorBody

type errorEnvelope struct {
	Error errorBody `json:"error"`
	Meta  meta      `json:"meta"`
} // @name ErrorResponse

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
