package httpapi

import (
	"log/slog"
	"net/http"

	detdomain "subscriptions_analyze/internal/detection/domain"
	detuse "subscriptions_analyze/internal/detection/usecase"
)

type detectionHandlers struct {
	svc *detuse.Service
	log *slog.Logger
}

// detectionRunDTO - объект detection_run. finished_at и found - null, пока поиск не завершён;
// error есть только у failed.
type detectionRunDTO struct {
	RunID      string  `json:"run_id" format:"uuid" example:"7e9f0a1b-2c3d-4e5f-a6b7-c8d9e0f1a2b3"`
	Status     string  `json:"status" enums:"queued,running,done,failed" example:"running"`
	StartedAt  string  `json:"started_at" format:"date-time" example:"2026-11-23T10:42:11.000Z"`
	FinishedAt *string `json:"finished_at" format:"date-time" extensions:"x-nullable" example:"2026-11-23T10:42:19.000Z"` // null, пока поиск не завершён
	Found      *int    `json:"found" extensions:"x-nullable" example:"4"`                                                 // сколько подписок найдено; не null только у done
	Error      *string `json:"error,omitempty" example:"поиск прерван"`                                                   // есть только у failed
} // @name DetectionRun

const runTimeLayout = "2006-01-02T15:04:05.000Z"

func toDetectionRunDTO(r detdomain.Run) detectionRunDTO {
	dto := detectionRunDTO{
		RunID: r.ID.String(), Status: string(r.Status), StartedAt: r.StartedAt.UTC().Format(runTimeLayout),
	}
	if r.FinishedAt != nil {
		s := r.FinishedAt.UTC().Format(runTimeLayout)
		dto.FinishedAt = &s
	}
	if r.Status == detdomain.StatusDone {
		dto.Found = r.Found
	}
	if r.Status == detdomain.StatusFailed {
		dto.Error = r.Error
	}
	return dto
}

type runDetectionRequest struct {
	CardID *string `json:"card_id" format:"uuid" extensions:"x-nullable" example:"5d0e7a14-8c3b-4f26-9a1e-2b6c4d8f0e37"` // искать только подписки со списаниями с этой карты (своя активная привязанная)
} // @name RunDetectionRequest

func (h *detectionHandlers) fail(w http.ResponseWriter, r *http.Request, err error) {
	HandleError(w, r, h.log, err)
}

// run - POST /detection/run: 202 для нового запуска, 200 для уже идущего.
//
// @Summary Запустить поиск подписок
// @Description Запускает асинхронный поиск подписок по операциям пользователя. Прогресс - GET /detection/status.
// @Description 202 - создан новый запуск; 200 - у пользователя уже идёт поиск, возвращается он.
// @Description Новый запуск не чаще раза в минуту (иначе 429). Тело запроса необязательно: без card_id поиск идёт по всем картам.
// @Tags Detection
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body runDetectionRequest false "Необязательный фильтр по карте"
// @Success 202 {object} successEnvelope{data=detectionRunDTO} "Создан новый запуск"
// @Success 200 {object} successEnvelope{data=detectionRunDTO} "Поиск уже выполняется - возвращён текущий запуск"
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - некорректный JSON или ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 404 {object} errorEnvelope "CARD_NOT_FOUND - карта не найдена, чужая, неактивная или не привязана"
// @Failure 429 {object} errorEnvelope "RATE_LIMITED - с прошлого запуска прошло меньше минуты"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Failure 503 {object} errorEnvelope "SERVICE_BUSY - очередь поиска переполнена"
// @Header 429 {integer} Retry-After "Секунд до следующей попытки"
// @Header 503 {integer} Retry-After "Секунд до следующей попытки"
// @Router /detection/run [post]
func (h *detectionHandlers) run(w http.ResponseWriter, r *http.Request) {
	var req runDetectionRequest
	if err := decodeJSON(w, r, &req, true); err != nil {
		h.fail(w, r, err)
		return
	}
	cardID, err := parseOptUUID("card_id", req.CardID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	run, created, err := h.svc.Start(r.Context(), detuse.StartInput{UserID: principal(r).UserID, CardID: cardID})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusAccepted
	}
	WriteData(w, r, status, toDetectionRunDTO(*run))
}

// status - GET /detection/status: последний запуск пользователя; data: null, если запусков не было.
//
// @Summary Статус последнего поиска
// @Description Последний запуск поиска пользователя. Если запусков ещё не было, data = null.
// @Tags Detection
// @Produce json
// @Security BearerAuth
// @Success 200 {object} successEnvelope{data=detectionRunDTO} "data = null, если запусков не было"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /detection/status [get]
func (h *detectionHandlers) status(w http.ResponseWriter, r *http.Request) {
	run, err := h.svc.Status(r.Context(), principal(r).UserID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if run == nil {
		WriteData(w, r, http.StatusOK, nil)
		return
	}
	WriteData(w, r, http.StatusOK, toDetectionRunDTO(*run))
}
