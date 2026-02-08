package adminlog

import "errors"

var (
	ErrInvalidLogLine = errors.New("invalid log line") // log line could not be parsed
	ErrSkipLine       = errors.New("skip line")        // no event for this type of log line
)
