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
	ActionAuthori Action  = "AUTHORIZE"
	ActionCapture Action = "CAPTURE"
	ActionVoid Action = "VOID"
	ActionRefund Action = "REFUND"
)
