package main

type State string
type Action string

const (
	StateNone       State = "NONE"
	StatePending    State = "PENDING"
	StateAuthorized State = "AUTHORIZED"
	StateCaptured   State = "CAPTURED"
	StateRefunded   State = "REFUNDED"
	StateVoided     State = "VOIDED"
	StateFailed     State = "FAILED"
	StateExpired    State = "EXPIRED"
)

const (
	ActionAuthorize Action = "AUTHORIZE"
	ActionCapture Action = "CAPTURE"
	ActionVoid    Action = "VOID"
	ActionRefund  Action = "REFUND"
)

//If I am currently in State X, and Action Y happens, what new State do I move to?
var states = map[State]map[Action]State{
	StateNone:{
		ActionAuthorize: StatePending
	},
	StateAuthorized: {
		ActionCapture: StateCaptured,
		ActionVoid: StateVoided,
	},
	StateCaptured: {
		ActionRefund: StateRefunded,
	},
}

func nextState(s State, a Action)(State, error){
	value, ok := states[s][a]
	if !ok{
		var emptyState State
		return emptyState, errors.New("State Not Available")
	}
	return value, nil
}