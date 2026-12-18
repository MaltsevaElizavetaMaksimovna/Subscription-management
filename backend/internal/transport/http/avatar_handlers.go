package httpapi

import (
	"errors"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/http"

	"subscriptions_analyze/internal/platform/validation"
	"subscriptions_analyze/internal/users/avatar"
)

type avatarHandlers struct {
	svc *avatar.Service
	log *slog.Logger
}

// maxAvatarBody - предел всего тела запроса: файл до avatar.MaxFileBytes плюс служебные части multipart.
const maxAvatarBody = avatar.MaxFileBytes + 256<<10

func (h *avatarHandlers) fail(w http.ResponseWriter, r *http.Request, err error) {
	HandleError(w, r, h.log, err)
}

// put - PUT /users/me/avatar: multipart/form-data с одним полем file (JPEG, PNG или WebP до 2 МБ).
// Тип проверяется по содержимому файла, а не по имени и Content-Type. Ответ - профиль с новым avatar_url.
//
// @Summary Загрузить аватар
// @Description multipart/form-data с одним полем file: JPEG, PNG или WebP до 2 МБ. Тип определяется по содержимому файла, а не по имени и Content-Type.
// @Description Ответ - профиль с новым avatar_url (к адресу добавлен параметр ?v=<время обновления> для сброса кэша).
// @Description Лимит: 20 запросов в час на пользователя.
// @Tags Users
// @Accept mpfd
// @Produce json
// @Security BearerAuth
// @Param file formData file true "Изображение (JPEG, PNG или WebP, до 2 МБ)"
// @Success 200 {object} successEnvelope{data=userDTO}
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - нет поля file или некорректный multipart (details.file)"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 413 {object} errorEnvelope "FILE_TOO_LARGE - файл больше 2 МБ"
// @Failure 415 {object} errorEnvelope "UNSUPPORTED_FILE_TYPE - допустимы JPEG, PNG и WebP"
// @Failure 429 {object} errorEnvelope "RATE_LIMITED - превышен лимит запросов"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Failure 503 {object} errorEnvelope "SERVICE_BUSY - сервис перегружен, повторите через Retry-After секунд"
// @Header 429 {integer} Retry-After "Секунд до следующей попытки"
// @Header 503 {integer} Retry-After "Секунд до следующей попытки"
// @Router /users/me/avatar [put]
func (h *avatarHandlers) put(w http.ResponseWriter, r *http.Request) {
	if r.ContentLength > maxAvatarBody {
		h.fail(w, r, avatar.ErrTooLarge)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxAvatarBody)
	data, err := readAvatarFile(r)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	u, err := h.svc.Upload(r.Context(), principal(r).UserID, data)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, toUserDTO(*u))
}

// remove - DELETE /users/me/avatar: удаляет иконку (идемпотентно), ответ - профиль с avatar_url: null.
//
// @Summary Удалить аватар
// @Description Идемпотентно. Ответ - профиль с avatar_url: null.
// @Tags Users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} successEnvelope{data=userDTO}
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /users/me/avatar [delete]
func (h *avatarHandlers) remove(w http.ResponseWriter, r *http.Request) {
	u, err := h.svc.Delete(r.Context(), principal(r).UserID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, toUserDTO(*u))
}

// readAvatarFile достаёт содержимое части "file" из multipart-запроса, читая не больше MaxFileBytes+1 байт.
// Остальные части игнорируются. Превышение предела - avatar.ErrTooLarge, отсутствие файла или
// неверный формат запроса - ошибка валидации поля file.
func readAvatarFile(r *http.Request) ([]byte, error) {
	mt, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "multipart/form-data" || params["boundary"] == "" {
		return nil, validation.New("file", "ожидается multipart/form-data с полем file")
	}
	mr := multipart.NewReader(r.Body, params["boundary"])
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			return nil, validation.New("file", "обязательное поле: передайте изображение в поле file")
		}
		if err != nil {
			return nil, bodyReadError(err)
		}
		if part.FormName() != "file" {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(part, avatar.MaxFileBytes+1))
		if err != nil {
			return nil, bodyReadError(err)
		}
		if len(data) > avatar.MaxFileBytes {
			return nil, avatar.ErrTooLarge
		}
		return data, nil
	}
}

// bodyReadError различает превышение лимита тела (413) и обрыв или порчу запроса (400).
func bodyReadError(err error) error {
	var mbe *http.MaxBytesError
	if errors.As(err, &mbe) {
		return avatar.ErrTooLarge
	}
	return validation.New("file", "не удалось прочитать запрос: ожидается корректный multipart/form-data")
}
