package httpapi

// Файл нужен ТОЛЬКО для генерации Swagger (swag init) и в рантайме не используется:
//   - модели ответов, которые хендлеры собирают из map[string]any или локальных типов;
//   - заглушки операций для маршрутов, которые обслуживает один общий хендлер
//     (/auth/me и действия над подпиской confirm|hide|reject|restore).
//
// При изменении формата ответа соответствующих хендлеров обновите и эти описания.

// ---- ответы, собираемые из map ---------------------------------------------

// deleteCardResult - data ответа DELETE /cards/{id}.
type deleteCardResult struct { //nolint:unused
	DeletedSubscriptions int64 `json:"deleted_subscriptions" example:"3"` // сколько подписок этой карты удалено вместе с историей сумм
} // @name DeleteCardResult

// pushTokenRegistered - data ответа PUT /devices/push-token.
type pushTokenRegistered struct { //nolint:unused
	Registered bool `json:"registered" example:"true"`
} // @name PushTokenRegistered

// pushTokenDeleted - data ответа DELETE /devices/push-token.
type pushTokenDeleted struct { //nolint:unused
	Deleted bool `json:"deleted" example:"true"`
} // @name PushTokenDeleted

// ---- синтетические данные --------------------------------------------------

// generateCardsResult - data ответа POST /synthetic/generate-cards.
type generateCardsResult struct { //nolint:unused
	Seed  int64     `json:"seed" example:"1764000000123"` // seed генерации: с ним можно воспроизвести содержимое
	Cards []cardDTO `json:"cards"`
} // @name GenerateCardsResult

// subscriptionTruthDoc - ожидаемая («истинная») подписка сценария.
type subscriptionTruthDoc struct { //nolint:unused
	Expected        bool   `json:"expected" example:"true"`
	Cadence         string `json:"cadence,omitempty" enums:"weekly,monthly,yearly" example:"monthly"`
	Amount          string `json:"amount,omitempty" example:"799.00"` // типичная (начальная) сумма
	FirstChargeDate string `json:"first_charge_date,omitempty" format:"date" example:"2025-12-03"`
	LastChargeDate  string `json:"last_charge_date,omitempty" format:"date" example:"2026-11-03"`
	Payments        int    `json:"payments,omitempty" example:"12"`
} // @name SyntheticSubscriptionTruth

// trialTruthDoc - описание пробного периода сценария.
type trialTruthDoc struct { //nolint:unused
	Detected              bool   `json:"detected"`
	Outcome               string `json:"outcome" enums:"converted,cancelled,active,not_a_trial" example:"converted"`
	DurationDays          int    `json:"duration_days,omitempty" example:"7"`
	ChargeAmount          string `json:"charge_amount,omitempty" example:"1.00"`
	Refunded              bool   `json:"refunded"`
	StartDate             string `json:"start_date,omitempty" format:"date"`
	ExpectedPaidStartDate string `json:"expected_paid_start_date,omitempty" format:"date"`
	Active                bool   `json:"active"`
	DaysToPaidStart       *int   `json:"days_to_paid_start_at_dataset_end,omitempty"`
	ChargeTransactionID   string `json:"charge_transaction_id,omitempty" format:"uuid"`
	RefundTransactionID   string `json:"refund_transaction_id,omitempty" format:"uuid"`
} // @name SyntheticTrialTruth

// truthEventDoc - событие в истории сценария (смена цены, пропуск, неудачное списание, возврат).
type truthEventDoc struct { //nolint:unused
	Type                 string `json:"type" enums:"price_change,missed_payment,failed_charge,refund" example:"price_change"`
	Date                 string `json:"date" format:"date" example:"2026-05-03"`
	TransactionID        string `json:"transaction_id,omitempty" format:"uuid"`
	RelatedTransactionID string `json:"related_transaction_id,omitempty" format:"uuid"` // для refund - исходное списание, для failed_charge - повторная попытка
	FromAmount           string `json:"from_amount,omitempty" example:"599.00"`
	ToAmount             string `json:"to_amount,omitempty" example:"799.00"`
} // @name SyntheticTruthEvent

// scenarioResultDoc - итог генерации одного сценария.
type scenarioResultDoc struct { //nolint:unused
	Scenario     string               `json:"scenario" example:"MONTHLY_FIXED"`
	Description  string               `json:"description"`
	Merchant     string               `json:"merchant" example:"Netflix"`
	CardID       string               `json:"card_id" format:"uuid"`
	Transactions int                  `json:"transactions" example:"12"` // сколько операций создано
	Subscription subscriptionTruthDoc `json:"subscription"`
	Trial        *trialTruthDoc       `json:"trial,omitempty"`
	Events       []truthEventDoc      `json:"events,omitempty"`
} // @name SyntheticScenarioResult

// generateHistoryResult - data ответа POST /synthetic/generate-history.
type generateHistoryResult struct { //nolint:unused
	Seed                int64               `json:"seed" example:"1764000000123"`
	From                string              `json:"from" format:"date" example:"2025-12-09"`
	To                  string              `json:"to" format:"date" example:"2026-12-09"`
	CardsUsed           []string            `json:"cards_used" format:"uuid"`
	CardsCreated        []cardDTO           `json:"cards_created"` // карты, созданные автоматически, если у пользователя не было активных
	TransactionsCreated int                 `json:"transactions_created" example:"412"`
	Scenarios           []scenarioResultDoc `json:"scenarios"`
	Skipped             []string            `json:"skipped"` // сценарии, которые не удалось разместить (причина - в тексте)
} // @name GenerateHistoryResult

// generateSubscriptionResult - data ответа POST /synthetic/generate-subscription.
type generateSubscriptionResult struct { //nolint:unused
	Seed                int64             `json:"seed" example:"1764000000123"`
	From                string            `json:"from" format:"date" example:"2025-12-09"`
	To                  string            `json:"to" format:"date" example:"2026-12-09"`
	CardID              string            `json:"card_id" format:"uuid"`
	CardsCreated        []cardDTO         `json:"cards_created"`
	TransactionsCreated int               `json:"transactions_created" example:"12"`
	Scenario            scenarioResultDoc `json:"scenario"`
} // @name GenerateSubscriptionResult

// resetResult - data ответа DELETE /synthetic/reset.
type resetResult struct { //nolint:unused
	DeletedCards        int64 `json:"deleted_cards" example:"2"`
	DeletedTransactions int64 `json:"deleted_transactions" example:"412"`
} // @name SyntheticResetResult

// scenarioInfoDoc - элемент справочника сценариев.
type scenarioInfoDoc struct { //nolint:unused
	Kind         string `json:"kind" example:"MONTHLY_FIXED"`
	Description  string `json:"description"`
	Subscription bool   `json:"subscription" example:"true"`         // true - сценарий должен распознаваться как подписка
	Cadence      string `json:"cadence,omitempty" example:"monthly"` // только у сценариев-подписок
} // @name SyntheticScenarioInfo

// scenariosResult - data ответа GET /synthetic/scenarios.
type scenariosResult struct { //nolint:unused
	// Алиас группы -> точные имена сценариев (monthly_sub, weekly_sub, yearly_sub, trial, utility, rent, ...).
	Aliases   map[string][]string `json:"aliases"`
	Scenarios []scenarioInfoDoc   `json:"scenarios"`
} // @name SyntheticScenarios

// ---- заглушки операций -----------------------------------------------------

// docAuthMe описывает алиас GET /auth/me (обслуживается тем же хендлером, что и GET /users/me).
//
// @Summary      Текущий пользователь (алиас)
// @Description  То же, что GET /users/me.
// @Tags         Auth
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  successEnvelope{data=userDTO}
// @Failure      401  {object}  errorEnvelope  "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure      500  {object}  errorEnvelope  "INTERNAL"
// @Router       /auth/me [get]
func docAuthMe() {} //nolint:unused

// docSubscriptionConfirm описывает POST /subscriptions/{id}/confirm.
//
// @Summary      Подтвердить найденную подписку
// @Description  Переход состояния pending → active. Тело запроса не нужно.
// @Description  То же действие одним вызовом: POST /subscriptions/{id}/state {"action":"confirm"}.
// @Tags         Subscriptions
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "ID подписки"  format(uuid)
// @Success      200  {object}  successEnvelope{data=subscriptionDTO}
// @Failure      401  {object}  errorEnvelope  "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure      404  {object}  errorEnvelope  "SUBSCRIPTION_NOT_FOUND"
// @Failure      409  {object}  errorEnvelope  "INVALID_STATE_TRANSITION - действие недоступно из текущего state"
// @Failure      500  {object}  errorEnvelope  "INTERNAL"
// @Router       /subscriptions/{id}/confirm [post]
func docSubscriptionConfirm() {} //nolint:unused

// docSubscriptionHide описывает POST /subscriptions/{id}/hide.
//
// @Summary      Скрыть подписку
// @Description  Переход состояния active → hidden (previous_state = active). Тело запроса не нужно.
// @Description  То же действие одним вызовом: POST /subscriptions/{id}/state {"action":"hide"}.
// @Tags         Subscriptions
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "ID подписки"  format(uuid)
// @Success      200  {object}  successEnvelope{data=subscriptionDTO}
// @Failure      401  {object}  errorEnvelope  "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure      404  {object}  errorEnvelope  "SUBSCRIPTION_NOT_FOUND"
// @Failure      409  {object}  errorEnvelope  "INVALID_STATE_TRANSITION - действие недоступно из текущего state"
// @Failure      500  {object}  errorEnvelope  "INTERNAL"
// @Router       /subscriptions/{id}/hide [post]
func docSubscriptionHide() {} //nolint:unused

// docSubscriptionReject описывает POST /subscriptions/{id}/reject.
//
// @Summary      Отклонить подписку («это не подписка»)
// @Description  Переход состояния pending | active → rejected (previous_state = прежнее состояние). Тело запроса не нужно.
// @Description  То же действие одним вызовом: POST /subscriptions/{id}/state {"action":"reject"}.
// @Tags         Subscriptions
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "ID подписки"  format(uuid)
// @Success      200  {object}  successEnvelope{data=subscriptionDTO}
// @Failure      401  {object}  errorEnvelope  "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure      404  {object}  errorEnvelope  "SUBSCRIPTION_NOT_FOUND"
// @Failure      409  {object}  errorEnvelope  "INVALID_STATE_TRANSITION - действие недоступно из текущего state"
// @Failure      500  {object}  errorEnvelope  "INTERNAL"
// @Router       /subscriptions/{id}/reject [post]
func docSubscriptionReject() {} //nolint:unused

// docSubscriptionRestore описывает POST /subscriptions/{id}/restore.
//
// @Summary      Вернуть скрытую или отклонённую подписку
// @Description  Переход состояния hidden | rejected → previous_state (по умолчанию active), previous_state очищается. Тело запроса не нужно.
// @Description  То же действие одним вызовом: POST /subscriptions/{id}/state {"action":"restore"}.
// @Tags         Subscriptions
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "ID подписки"  format(uuid)
// @Success      200  {object}  successEnvelope{data=subscriptionDTO}
// @Failure      401  {object}  errorEnvelope  "UNAUTHORIZED, TOKEN_EXPIRED, SESSION_REVOKED"
// @Failure      404  {object}  errorEnvelope  "SUBSCRIPTION_NOT_FOUND"
// @Failure      409  {object}  errorEnvelope  "INVALID_STATE_TRANSITION - действие недоступно из текущего state"
// @Failure      500  {object}  errorEnvelope  "INTERNAL"
// @Router       /subscriptions/{id}/restore [post]
func docSubscriptionRestore() {} //nolint:unused
