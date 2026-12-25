// Package httpapi exposes the service over HTTP: routes, middlewares and the
// translation of errors.
package httpapi

import (
	"net/http"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/AF2B/fintrack-domain/calendar"
)

const maxBodyBytes = 1 << 20

// RequestObserver records the finished requests.
type RequestObserver interface {
	ObserveRequest(route string, status int, duration time.Duration)
}

// Dependencies holds what the API needs. Every field is required.
type Dependencies struct {
	Logger     *logrus.Logger
	Observer   RequestObserver
	Source     Source
	Typesetter Typesetter
	// Today returns the current day where the people live.
	Today func() calendar.Date
}

type api struct {
	logger     *logrus.Logger
	observer   RequestObserver
	source     Source
	typesetter Typesetter
	today      func() calendar.Date
}

// New builds the handler of the public API, middlewares included.
func New(dependencies *Dependencies) http.Handler {
	service := &api{
		logger:     dependencies.Logger,
		observer:   dependencies.Observer,
		source:     dependencies.Source,
		typesetter: dependencies.Typesetter,
		today:      dependencies.Today,
	}
	return service.withMiddlewares(service.routes())
}

func (a *api) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.handleHealth)
	mux.HandleFunc("GET /readyz", a.handleHealth)
	a.reportRoutes(mux)
	return mux
}

// handleHealth answers whether the process is alive and able to serve. The
// service keeps nothing, so both questions have the same answer.
func (*api) handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}
