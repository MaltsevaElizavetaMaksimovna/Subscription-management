package domain

import (
	"errors"
	"testing"
)

func TestApplyAction(t *testing.T) {
	active, pending, hidden, rejected := StateActive, StatePending, StateHidden, StateRejected
	type want struct {
		state State
		prev  *State
		err   bool
	}
	cases := []struct {
		name string
		cur  State
		prev *State
		act  Action
		want want
	}{
		{"confirm pending", StatePending, nil, ActionConfirm, want{state: StateActive}},
		{"confirm active", StateActive, nil, ActionConfirm, want{err: true}},
		{"confirm hidden", StateHidden, &active, ActionConfirm, want{err: true}},
		{"confirm rejected", StateRejected, &pending, ActionConfirm, want{err: true}},

		{"hide active", StateActive, nil, ActionHide, want{state: StateHidden, prev: &active}},
		{"hide pending", StatePending, nil, ActionHide, want{err: true}},
		{"hide hidden", StateHidden, &active, ActionHide, want{err: true}},
		{"hide rejected", StateRejected, &pending, ActionHide, want{err: true}},

		{"reject pending", StatePending, nil, ActionReject, want{state: StateRejected, prev: &pending}},
		{"reject active", StateActive, nil, ActionReject, want{state: StateRejected, prev: &active}},
		{"reject hidden", StateHidden, &active, ActionReject, want{err: true}},
		{"reject rejected", StateRejected, &pending, ActionReject, want{err: true}},

		{"restore hidden", StateHidden, &active, ActionRestore, want{state: StateActive}},
		{"restore rejected from pending", StateRejected, &pending, ActionRestore, want{state: StatePending}},
		{"restore rejected from active", StateRejected, &active, ActionRestore, want{state: StateActive}},
		{"restore without previous", StateHidden, nil, ActionRestore, want{state: StateActive}},
		{"restore broken previous", StateHidden, &rejected, ActionRestore, want{state: StateActive}},
		{"restore broken previous hidden", StateRejected, &hidden, ActionRestore, want{state: StateActive}},
		{"restore active", StateActive, nil, ActionRestore, want{err: true}},
		{"restore pending", StatePending, nil, ActionRestore, want{err: true}},

		{"unknown action", StateActive, nil, Action("delete"), want{err: true}},
		{"empty action", StateActive, nil, Action(""), want{err: true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ApplyAction(c.cur, c.prev, c.act)
			if c.want.err {
				if !errors.Is(err, ErrInvalidTransition) {
					t.Fatalf("want ErrInvalidTransition, got %v (%+v)", err, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.State != c.want.state {
				t.Errorf("state = %s, want %s", got.State, c.want.state)
			}
			switch {
			case got.PreviousState == nil && c.want.prev != nil:
				t.Errorf("previous_state = nil, want %s", *c.want.prev)
			case got.PreviousState != nil && c.want.prev == nil:
				t.Errorf("previous_state = %s, want nil", *got.PreviousState)
			case got.PreviousState != nil && *got.PreviousState != *c.want.prev:
				t.Errorf("previous_state = %s, want %s", *got.PreviousState, *c.want.prev)
			}
		})
	}
}

// Цикл hide -> restore и reject -> restore возвращает исходное состояние и очищает previous_state.
func TestApplyActionRoundTrip(t *testing.T) {
	for _, start := range []State{StateActive, StatePending} {
		act := ActionReject
		if start == StateActive {
			act = ActionHide
		}
		step1, err := ApplyAction(start, nil, act)
		if err != nil {
			t.Fatalf("%s from %s: %v", act, start, err)
		}
		step2, err := ApplyAction(step1.State, step1.PreviousState, ActionRestore)
		if err != nil {
			t.Fatalf("restore: %v", err)
		}
		if step2.State != start || step2.PreviousState != nil {
			t.Errorf("round trip from %s: got %+v", start, step2)
		}
	}
}
