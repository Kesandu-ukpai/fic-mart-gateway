package main

type State string
type Action string

const (
	StateNone State = "NONE"
	StatePending State = "PENDING"
	StateAuthorized State = "AUTHORIZED"
	StateCaptured State = "CAPTURED"
	StateRefunded State = "REFUNDED"
	StateVoided State = "VOIDED"
	StateFailed State = "FAILED"
	StateExpired State = "EXPIRED"
)

const (
	ActionAuthorize State  = "AUTHORIZE"
	ActionCapture State = "CAPTURE"
	ActionVoid State = "VOID"
	ActionRefund State = "REFUND"
)
