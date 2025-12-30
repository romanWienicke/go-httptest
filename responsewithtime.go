package httptest

import (
	"net/http"
	"time"
)

type ResponseWithTime struct {
	Response *http.Response
	Elapsed  time.Duration
}
