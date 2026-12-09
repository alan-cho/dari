package errors

type Code string

const (
	EndOfInput      Code = "END_OF_INPUT"
	InputRead       Code = "INPUT_READ"
	APIRequest      Code = "API_REQUEST"
	MissingEnv      Code = "MISSING_ENV"
	InvalidEnv      Code = "INVALID_ENV"
	Truncated       Code = "TRUNCATED"
	Refused         Code = "REFUSED"
	UnexpectedStop  Code = "UNEXPECTED_STOP"
	BadRequest      Code = "BAD_REQUEST"
	Internal        Code = "INTERNAL"
	ServerRequest   Code = "SERVER_REQUEST"
	ServerResponse  Code = "SERVER_RESPONSE"
	MissingVersion  Code = "MISSING_VERSION"
	InvalidCases    Code = "INVALID_CASES"
	GradeSetup      Code = "GRADE_SETUP"
	RecordWrite     Code = "RECORD_WRITE"
	TurnLimit       Code = "TURN_LIMIT"
	ToolSetup       Code = "TOOL_SETUP"
	BrokerSetup     Code = "BROKER_SETUP"
	ToolUnavailable Code = "TOOL_UNAVAILABLE"
	BrokerRequest   Code = "BROKER_REQUEST"
	EmptyReply      Code = "EMPTY_REPLY"
)

const unrecognizedDescription = "unrecognized error code"

var descriptions = map[Code]string{
	EndOfInput:      "input was closed",
	InputRead:       "failed to read from the terminal",
	APIRequest:      "request to the model failed",
	MissingEnv:      "required environment variable is not set",
	InvalidEnv:      "environment variable has an invalid value",
	Truncated:       "model reply was cut off at the token limit",
	Refused:         "model declined to respond",
	UnexpectedStop:  "model stopped for an unhandled reason",
	BadRequest:      "request is invalid",
	Internal:        "server failed unexpectedly",
	ServerRequest:   "failed to reach the server",
	ServerResponse:  "server returned an unreadable response",
	MissingVersion:  "harness version is not embedded in the binary",
	InvalidCases:    "eval cases could not be read",
	GradeSetup:      "eval could not prepare a reply for grading",
	RecordWrite:     "eval run could not be saved",
	TurnLimit:       "model reached the turn limit before finishing",
	ToolSetup:       "tool workspace is missing or unwritable",
	BrokerSetup:     "broker could not be set up",
	ToolUnavailable: "requested tool cannot run on this server",
	BrokerRequest:   "request to the broker failed",
	EmptyReply:      "model replied with no text and no tool call",
}

func describe(code Code) string {
	if description, ok := descriptions[code]; ok {
		return description
	}
	return unrecognizedDescription
}
