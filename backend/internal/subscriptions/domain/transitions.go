package domain

// Action - действие пользователя над статусом подписки.
type Action string

const (
	ActionConfirm Action = "confirm" // pending -> active
	ActionHide    Action = "hide"    // active -> hidden
	ActionReject  Action = "reject"  // pending | active -> rejected
	ActionRestore Action = "restore" // hidden | rejected -> previous_state (по умолчанию active)
)

func (a Action) Valid() bool {
	switch a {
	case ActionConfirm, ActionHide, ActionReject, ActionRestore:
		return true
	}
	return false
}

// Transition - новое состояние подписки после действия.
type Transition struct {
	State         State
	PreviousState *State // nil -> previous_state в БД очищается (NULL)
}

// ApplyAction вычисляет переход по таблице допустимых действий. Чистая функция: ничего не пишет.
// Недопустимое действие из текущего статуса (или неизвестное действие) - ErrInvalidTransition.
//
//	confirm: pending -> active            previous_state не меняется
//	hide:    active -> hidden             previous_state = active
//	reject:  pending|active -> rejected   previous_state = прежнее состояние
//	restore: hidden|rejected -> previous_state (пусто -> active), previous_state очищается
//
// Пробный период - не состояние: подписка остаётся is_trial, поэтому restore возвращает её в active.
func ApplyAction(cur State, prev *State, a Action) (Transition, error) {
	switch a {
	case ActionConfirm:
		if cur == StatePending {
			return Transition{State: StateActive, PreviousState: prev}, nil
		}
	case ActionHide:
		if cur == StateActive {
			return Transition{State: StateHidden, PreviousState: statePtr(StateActive)}, nil
		}
	case ActionReject:
		if cur == StatePending || cur == StateActive {
			return Transition{State: StateRejected, PreviousState: statePtr(cur)}, nil
		}
	case ActionRestore:
		if cur == StateHidden || cur == StateRejected {
			target := StateActive
			// Возвращаемся только в «рабочее» состояние; hidden/rejected в previous_state не бывает,
			// но на случай повреждённых данных восстанавливаем в active.
			if prev != nil && (*prev == StateActive || *prev == StatePending) {
				target = *prev
			}
			return Transition{State: target, PreviousState: nil}, nil
		}
	}
	return Transition{}, ErrInvalidTransition
}

func statePtr(s State) *State { return &s }
