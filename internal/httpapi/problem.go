package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/AF2B/fintrack-reporting/internal/logging"
)

const (
	contentTypeHeader  = "Content-Type"
	problemContentType = "application/problem+json"
	// statusClientLeft is the one nginx records for the same case. Nobody reads
	// the answer: it keeps the request out of the failures of the service.
	statusClientLeft = 499
)

// problem is an error the client may see. The code is stable: clients compare
// it, and never the title. Internal details stay in the log.
type problem struct {
	status int
	code   string
	title  string
}

var (
	internalError      = problem{http.StatusInternalServerError, "internal_error", "Something went wrong"}
	unauthenticated    = problem{http.StatusUnauthorized, "unauthenticated", "The request has no owner"}
	invalidMonth       = problem{http.StatusBadRequest, "invalid_request", "The month is not valid"}
	unavailable        = problem{http.StatusServiceUnavailable, "unavailable", "Too many reports at once"}
	serviceUnavailable = problem{http.StatusBadGateway, "service_unavailable", "A service does not answer"}
	clientLeft         = problem{statusClientLeft, "client_left", "The client did not wait for the answer"}
)

// problemBody is the RFC 9457 representation of a problem.
type problemBody struct {
	Title     string `json:"title"`
	Status    int    `json:"status"`
	Code      string `json:"code"`
	RequestID string `json:"request_id"`
}

func (a *api) writeProblem(
	w http.ResponseWriter,
	r *http.Request,
	cause problem,
) {
	w.Header().Set(contentTypeHeader, problemContentType)
	a.writeBody(w, r, cause.status, problemBody{
		Title:     cause.title,
		Status:    cause.status,
		Code:      cause.code,
		RequestID: logging.RequestID(r.Context()),
	})
}

func (a *api) writeBody(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	body any,
) {
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		a.logger.WithContext(r.Context()).WithError(err).Warn("response not written")
	}
}
