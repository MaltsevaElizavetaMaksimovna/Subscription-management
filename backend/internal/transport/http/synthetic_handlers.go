package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	datagenerator "subscriptions_analyze/internal/core/data_generator"
	"subscriptions_analyze/internal/platform/validation"
)

type syntheticHandlers struct {
	svc *datagenerator.Service
	log *slog.Logger
}

func (h *syntheticHandlers) fail(w http.ResponseWriter, r *http.Request, err error) {
	HandleError(w, r, h.log, err)
}

// rejectForeignUser: user_id в теле не нужен — пользователь берётся из JWT. Свой id игнорируется,
// чужой — 403 (генерировать данные можно только для себя).
func (h *syntheticHandlers) rejectForeignUser(w http.ResponseWriter, r *http.Request, bodyUserID *string) bool {
	if bodyUserID == nil || *bodyUserID == "" || *bodyUserID == principal(r).UserID.String() {
		return false
	}
	WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "Генерировать данные можно только для себя: user_id берётся из токена", nil)
	return true
}

type generateCardsRequest struct {
	UserID *string `json:"user_id" format:"uuid" extensions:"x-nullable"`                     // необязателен: пользователь берётся из токена
	Count  *int    `json:"count" minimum:"1" maximum:"5" extensions:"x-nullable" example:"2"` // сколько карт создать; по умолчанию - случайно 2-3. Всего у пользователя не больше 5 синтетических карт
	Seed   *int64  `json:"seed" extensions:"x-nullable" example:"1764000000123"`              // seed генератора: с тем же seed результат воспроизводится
} // @name GenerateCardsRequest

type generateHistoryRequest struct {
	UserID    *string  `json:"user_id" format:"uuid" extensions:"x-nullable"`                        // необязателен: пользователь берётся из токена
	Months    *int     `json:"months" minimum:"6" maximum:"36" extensions:"x-nullable" example:"12"` // период, заканчивающийся сегодня; по умолчанию 12. Нельзя вместе с from/to
	From      *string  `json:"from" format:"date" extensions:"x-nullable" example:"2025-12-01"`      // начало периода; указывается вместе с to
	To        *string  `json:"to" format:"date" extensions:"x-nullable" example:"2026-11-30"`        // конец периода; не в будущем
	Scenarios []string `json:"scenarios" example:"monthly_sub,trial"`                                // алиасы групп или точные имена сценариев (GET /synthetic/scenarios); пусто - случайный набор
	CardIDs   []string `json:"card_ids" format:"uuid" maxItems:"20"`                                 // карты, по которым генерировать; пусто - все активные (при их отсутствии создаются новые)
	Seed      *int64   `json:"seed" extensions:"x-nullable" example:"1764000000123"`                 // seed генератора
} // @name GenerateHistoryRequest

type generateSubscriptionRequest struct {
	UserID       *string      `json:"user_id" format:"uuid" extensions:"x-nullable"`                                                        // необязателен: пользователь берётся из токена
	Scenario     string       `json:"scenario" example:"monthly_sub"`                                                                       // алиас или точное имя сценария (GET /synthetic/scenarios)
	Cadence      string       `json:"cadence" enums:"weekly,monthly,yearly" example:"monthly"`                                              // периодичность подписки
	MerchantName *string      `json:"merchant_name" validate:"omitempty,max=255" extensions:"x-nullable" maxLength:"255" example:"Netflix"` // свой получатель
	Amount       *json.Number `json:"amount" swaggertype:"number" extensions:"x-nullable" example:"799.00"`                                 // сумма списания
	CardID       *string      `json:"card_id" format:"uuid" extensions:"x-nullable"`                                                        // по умолчанию - карта по умолчанию, первая активная или новая синтетическая
	From         *string      `json:"from" format:"date" extensions:"x-nullable" example:"2025-12-01"`                                      // начало периода; указывается вместе с to; по умолчанию - последние 12 месяцев (для yearly - 36)
	To           *string      `json:"to" format:"date" extensions:"x-nullable" example:"2026-11-30"`                                        // конец периода; не в будущем
	Seed         *int64       `json:"seed" extensions:"x-nullable" example:"1764000000123"`                                                 // seed генератора
} // @name GenerateSubscriptionRequest

// @Summary Сгенерировать синтетические карты
// @Description Создаёт тестовые карты (is_synthetic = true). Всего у пользователя может быть не больше 5 синтетических карт.
// @Description Поле user_id в теле необязательно и нужно только для совместимости: пользователь всегда берётся из токена; свой id игнорируется, чужой - 403.
// @Description Лимит: 10 запросов в час на пользователя (общий для трёх методов generate-*).
// @Description Тело запроса необязательно.
// @Tags Synthetic
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body generateCardsRequest false "Параметры генерации"
// @Success 201 {object} successEnvelope{data=generateCardsResult}
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - некорректный JSON или ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 403 {object} errorEnvelope "FORBIDDEN - в user_id передан чужой id (генерировать данные можно только для себя)"
// @Failure 429 {object} errorEnvelope "RATE_LIMITED - превышен лимит генерации"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Header 429 {integer} Retry-After "Секунд до следующей попытки"
// @Router /synthetic/generate-cards [post]
func (h *syntheticHandlers) generateCards(w http.ResponseWriter, r *http.Request) {
	var req generateCardsRequest
	if err := decodeJSON(w, r, &req, true); err != nil {
		h.fail(w, r, err)
		return
	}
	if h.rejectForeignUser(w, r, req.UserID) {
		return
	}
	res, err := h.svc.GenerateCards(r.Context(), principal(r).UserID, datagenerator.CardsInput{Count: req.Count, Seed: req.Seed})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusCreated, map[string]any{"seed": res.Seed, "cards": toCardDTOs(res.Cards)})
}

// @Summary Сгенерировать историю операций
// @Description Создаёт синтетические операции по сценариям (подписки разной периодичности, пробные периоды, разовые платежи и т. д.) для всех активных карт пользователя либо для card_ids.
// @Description Период задаётся либо months (6-36, по умолчанию 12), либо парой from/to; одновременно нельзя. Конец периода не может быть в будущем.
// @Description В ответе - «эталон»: какие сценарии созданы и какой результат должен дать поиск подписок. Сценарии, которые не удалось разместить, перечислены в skipped.
// @Description Поле user_id в теле необязательно и нужно только для совместимости: пользователь всегда берётся из токена; свой id игнорируется, чужой - 403.
// @Description Лимит: 10 запросов в час на пользователя (общий для трёх методов generate-*).
// @Description Тело запроса необязательно.
// @Tags Synthetic
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body generateHistoryRequest false "Параметры генерации"
// @Success 201 {object} successEnvelope{data=generateHistoryResult}
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - некорректный JSON или ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 403 {object} errorEnvelope "FORBIDDEN - в user_id передан чужой id (генерировать данные можно только для себя)"
// @Failure 404 {object} errorEnvelope "CARD_NOT_FOUND - одна из card_ids не найдена"
// @Failure 429 {object} errorEnvelope "RATE_LIMITED - превышен лимит генерации"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Header 429 {integer} Retry-After "Секунд до следующей попытки"
// @Router /synthetic/generate-history [post]
func (h *syntheticHandlers) generateHistory(w http.ResponseWriter, r *http.Request) {
	var req generateHistoryRequest
	if err := decodeJSON(w, r, &req, true); err != nil {
		h.fail(w, r, err)
		return
	}
	if h.rejectForeignUser(w, r, req.UserID) {
		return
	}
	var v validation.Collector
	from, err := parseOptDate("from", req.From)
	if err != nil {
		v.Add("from", "дата в формате ГГГГ-ММ-ДД")
	}
	to, err := parseOptDate("to", req.To)
	if err != nil {
		v.Add("to", "дата в формате ГГГГ-ММ-ДД")
	}
	cardIDs := make([]uuid.UUID, 0, len(req.CardIDs))
	for _, s := range req.CardIDs {
		id, err := uuid.Parse(s)
		if err != nil {
			v.Add("card_ids", "некорректный идентификатор карты: "+s)
			break
		}
		cardIDs = append(cardIDs, id)
	}
	if err := v.Err(); err != nil {
		h.fail(w, r, err)
		return
	}
	res, err := h.svc.GenerateHistory(r.Context(), principal(r).UserID, datagenerator.HistoryInput{
		Months: req.Months, From: from, To: to, Scenarios: req.Scenarios, CardIDs: cardIDs, Seed: req.Seed,
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusCreated, map[string]any{
		"seed": res.Seed, "from": res.From.Format(dateLayout), "to": res.To.Format(dateLayout),
		"cards_used": res.CardsUsed, "cards_created": toCardDTOs(res.CardsCreated),
		"transactions_created": res.TransactionsCreated, "scenarios": res.Scenarios, "skipped": nonNil(res.Skipped),
	})
}

// @Summary Сгенерировать одну подписку
// @Description Создаёт историю операций одной подписки по сценарию или периодичности, с нужным получателем, суммой и диапазоном дат.
// @Description Если период не задан, берутся последние 12 месяцев (для yearly - 36). Конец периода не может быть в будущем.
// @Description Поле user_id в теле необязательно и нужно только для совместимости: пользователь всегда берётся из токена; свой id игнорируется, чужой - 403.
// @Description Лимит: 10 запросов в час на пользователя (общий для трёх методов generate-*).
// @Tags Synthetic
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body generateSubscriptionRequest true "Параметры подписки"
// @Success 201 {object} successEnvelope{data=generateSubscriptionResult}
// @Failure 400 {object} errorEnvelope "VALIDATION_ERROR - некорректный JSON или ошибка валидации; в error.details поле → сообщение"
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 403 {object} errorEnvelope "FORBIDDEN - в user_id передан чужой id (генерировать данные можно только для себя)"
// @Failure 404 {object} errorEnvelope "CARD_NOT_FOUND - карта не найдена"
// @Failure 429 {object} errorEnvelope "RATE_LIMITED - превышен лимит генерации"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Header 429 {integer} Retry-After "Секунд до следующей попытки"
// @Router /synthetic/generate-subscription [post]
func (h *syntheticHandlers) generateSubscription(w http.ResponseWriter, r *http.Request) {
	var req generateSubscriptionRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		h.fail(w, r, err)
		return
	}
	if err := validateStruct(req); err != nil {
		h.fail(w, r, err)
		return
	}
	if h.rejectForeignUser(w, r, req.UserID) {
		return
	}
	var v validation.Collector
	from, err := parseOptDate("from", req.From)
	if err != nil {
		v.Add("from", "дата в формате ГГГГ-ММ-ДД")
	}
	to, err := parseOptDate("to", req.To)
	if err != nil {
		v.Add("to", "дата в формате ГГГГ-ММ-ДД")
	}
	cardID, err := parseOptUUID("card_id", req.CardID)
	if err != nil {
		v.Add("card_id", "некорректный идентификатор")
	}
	var amount *decimal.Decimal
	if req.Amount != nil {
		a, err := decimal.NewFromString(string(*req.Amount))
		if err != nil {
			v.Add("amount", "некорректная сумма")
		}
		amount = &a
	}
	if err := v.Err(); err != nil {
		h.fail(w, r, err)
		return
	}
	res, err := h.svc.GenerateSubscription(r.Context(), principal(r).UserID, datagenerator.SubscriptionInput{
		Scenario: req.Scenario, Cadence: req.Cadence, MerchantName: req.MerchantName, Amount: amount,
		CardID: cardID, From: from, To: to, Seed: req.Seed,
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusCreated, map[string]any{
		"seed": res.Seed, "from": res.From.Format(dateLayout), "to": res.To.Format(dateLayout),
		"card_id": res.CardID, "cards_created": toCardDTOs(res.CardsCreated),
		"transactions_created": res.TransactionsCreated, "scenario": res.Scenario,
	})
}

// @Summary Удалить синтетические данные
// @Description Удаляет синтетические операции и синтетические карты (без операций) пользователя. Данные, добавленные вручную (is_synthetic = false), не затрагиваются.
// @Tags Synthetic
// @Produce json
// @Security BearerAuth
// @Success 200 {object} successEnvelope{data=resetResult}
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /synthetic/reset [delete]
func (h *syntheticHandlers) reset(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.Reset(r.Context(), principal(r).UserID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	WriteData(w, r, http.StatusOK, map[string]any{
		"deleted_cards": res.DeletedCards, "deleted_transactions": res.DeletedTransactions,
	})
}

// scenarios — справочник: алиасы групп и все точные имена сценариев.
//
// @Summary Справочник сценариев генерации
// @Description Алиасы групп сценариев и все точные имена сценариев; используются в поле scenarios методов generate-history и generate-subscription.
// @Tags Synthetic
// @Produce json
// @Security BearerAuth
// @Success 200 {object} successEnvelope{data=scenariosResult}
// @Failure 401 {object} errorEnvelope "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure 500 {object} errorEnvelope "INTERNAL"
// @Router /synthetic/scenarios [get]
func (h *syntheticHandlers) scenarios(w http.ResponseWriter, r *http.Request) {
	type item struct {
		Kind         datagenerator.ScenarioKind `json:"kind"`
		Description  string                     `json:"description"`
		Subscription bool                       `json:"subscription"`
		Cadence      string                     `json:"cadence,omitempty"`
	}
	var list []item
	for _, s := range datagenerator.Scenarios() {
		list = append(list, item{s.Kind, s.Description, s.Subscription, s.Cadence})
	}
	WriteData(w, r, http.StatusOK, map[string]any{"aliases": datagenerator.ScenarioAliases(), "scenarios": list})
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
