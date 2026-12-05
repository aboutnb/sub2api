package service

import (
	"errors"
)

var ErrCodexTicketResponseRejected = errors.New("ticket response rejected; upstream may have charged; request was not replayed")
