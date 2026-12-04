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
	RunID      string  `json:"run_id"`
	Status     string  `json:"status"`
	StartedAt  string  `json:"started_at"`
	FinishedAt *string `json:"finished_at"`
	Found      *int    `json:"found"`
	Error      *string `json:"error,omitempty"`
}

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
	CardID *string `json:"card_id"`
}

func (h *detectionHandlers) fail(w http.ResponseWriter, r *http.Request, err error) {
	HandleError(w, r, h.log, err)
}

// run - POST /detection/run: 202 для нового запуска, 200 для уже идущего.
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
