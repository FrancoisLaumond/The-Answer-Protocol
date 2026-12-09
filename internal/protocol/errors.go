package protocol

type ErrorCode string

const (
	ErrSyntax         ErrorCode = "BAD_SYNTAX"    // malformed line
	ErrEncoding       ErrorCode = "BAD_ENCODING"  // not UTF-8
	ErrUnknownCommand ErrorCode = "UNKNOWN_CMD"   // verb not recognized
	ErrBadArgs        ErrorCode = "BAD_ARGS"      // wrong number/shape of args
	ErrNotConnected   ErrorCode = "NOT_CONNECTED" // command before CONNECT
	ErrNameTaken      ErrorCode = "NAME_TAKEN"    // CONNECT with a used name
	ErrNotFound       ErrorCode = "NOT_FOUND"     // no such item/npc/exit/player
	ErrForbidden      ErrorCode = "FORBIDDEN"     // allowed command, not now
	ErrTooLong        ErrorCode = "TOO_LONG"      // line over MaxLineBytes
	ErrRateLimited    ErrorCode = "RATE_LIMITED"  // flooding
	ErrInternal       ErrorCode = "INTERNAL"      // server bug
)

type ProtoError struct {
	Code ErrorCode
	Msg  string
}

func newErr(code ErrorCode, msg string) *ProtoError {
	return &ProtoError{Code: code, Msg: msg}
}

func NewError(code ErrorCode, msg string) *ProtoError { return newErr(code, msg) }

func (e *ProtoError) Error() string { return string(e.Code) + ": " + e.Msg }

func (e *ProtoError) Line() string { return Err(e.Code, e.Msg) }
