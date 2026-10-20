package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"

	"subscriptions_analyze/internal/auth/domain"
)

const maxBodyBytes = 16 << 10 // 16 КБ

var validate = func() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			return f.Name
		}
		return name
	})
	return v
}()

func bodyError(msg string) error { return domain.NewValidationError("body", msg) }

// decodeJSON читает тело запроса: Content-Type application/json, лимит 16 КБ, неизвестные поля запрещены.
// allowEmpty разрешает пустое тело (dst остаётся нулевым).
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any, allowEmpty bool) error {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return bodyError("тело запроса слишком большое (максимум 16 КБ)")
		}
		return bodyError("не удалось прочитать тело запроса")
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		if allowEmpty {
			return nil
		}
		return bodyError("пустое тело запроса")
	}
	mt, _, perr := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if perr != nil || mt != "application/json" {
		return bodyError("Content-Type должен быть application/json")
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var syn *json.SyntaxError
		var typ *json.UnmarshalTypeError
		switch {
		case errors.As(err, &syn), errors.Is(err, io.ErrUnexpectedEOF):
			return bodyError("некорректный JSON")
		case errors.As(err, &typ):
			return domain.NewValidationError(typ.Field, "значение неверного типа")
		case strings.HasPrefix(err.Error(), "json: unknown field"):
			return bodyError("неизвестное поле: " + strings.TrimPrefix(err.Error(), "json: unknown field "))
		}
		return bodyError("некорректный JSON")
	}
	if dec.More() {
		return bodyError("после JSON-объекта найдены лишние данные")
	}
	return nil
}

// validateStruct проверяет теги validate и возвращает ValidationError с сообщениями на русском.
func validateStruct(v any) error {
	err := validate.Struct(v)
	if err == nil {
		return nil
	}
	var ves validator.ValidationErrors
	if !errors.As(err, &ves) {
		return err
	}
	fields := map[string]string{}
	for _, fe := range ves {
		switch fe.Tag() {
		case "required":
			fields[fe.Field()] = "обязательное поле"
		case "max":
			fields[fe.Field()] = fmt.Sprintf("слишком длинное значение (максимум %s)", fe.Param())
		default:
			fields[fe.Field()] = "некорректное значение"
		}
	}
	return &domain.ValidationError{Fields: fields}
}
