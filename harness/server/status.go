package server

import (
	"net/http"

	herrors "dari/harness/errors"
)

var statuses = map[herrors.Code]int{
	herrors.BadRequest:      http.StatusBadRequest,
	herrors.ToolUnavailable: http.StatusBadRequest,
	herrors.Truncated:       http.StatusUnprocessableEntity,
	herrors.Refused:         http.StatusUnprocessableEntity,
	herrors.TurnLimit:       http.StatusUnprocessableEntity,
	herrors.EmptyReply:      http.StatusUnprocessableEntity,
	herrors.APIRequest:      http.StatusBadGateway,
	herrors.UnexpectedStop:  http.StatusBadGateway,
	herrors.BrokerRequest:   http.StatusBadGateway,
}

func statusFor(code herrors.Code) int {
	if status, ok := statuses[code]; ok {
		return status
	}
	return http.StatusInternalServerError
}

var clientFixable = []herrors.Code{herrors.BadRequest, herrors.ToolUnavailable, herrors.BrokerRequest, herrors.EmptyReply}
