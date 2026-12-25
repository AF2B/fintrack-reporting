package httpapi

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/AF2B/fintrack-domain/calendar"

	"github.com/AF2B/fintrack-reporting/internal/report"
	"github.com/AF2B/fintrack-reporting/internal/typeset"
)

const (
	ownerHeader    = "X-Owner-ID"
	monthParameter = "month"
)

// Source reads what the other services keep about an owner.
type Source interface {
	Month(ctx context.Context, owner uuid.UUID, month calendar.Month) (*report.Month, error)
	History(ctx context.Context, owner uuid.UUID) (*report.History, error)
	Archived(ctx context.Context, owner uuid.UUID) ([]report.Transaction, error)
	Categories(ctx context.Context, owner uuid.UUID) (report.Labels, error)
	Goals(ctx context.Context, owner uuid.UUID) ([]report.Goal, error)
}

// Typesetter turns a template and its data into a PDF.
type Typesetter interface {
	PDF(ctx context.Context, template string, data any) ([]byte, error)
}

func (a *api) reportRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /reports/months/{month}", a.owned(a.handleMonth))
	mux.HandleFunc("GET /reports/history", a.owned(a.handleHistory))
}

// owned answers 401 without an owner. The gateway sets the header, and nobody
// else reaches the service.
func (a *api) owned(next func(http.ResponseWriter, *http.Request, uuid.UUID)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, err := uuid.Parse(r.Header.Get(ownerHeader))
		if err != nil || owner == uuid.Nil {
			a.writeProblem(w, r, unauthenticated)
			return
		}
		next(w, r, owner)
	}
}

func (a *api) handleMonth(w http.ResponseWriter, r *http.Request, owner uuid.UUID) {
	month, err := calendar.ParseMonth(r.PathValue(monthParameter))
	if err != nil {
		a.writeProblem(w, r, invalidMonth)
		return
	}
	var (
		view   *report.Month
		labels report.Labels
		goals  []report.Goal
	)
	group, ctx := errgroup.WithContext(r.Context())
	group.Go(func() (err error) { view, err = a.source.Month(ctx, owner, month); return err })
	group.Go(func() (err error) { labels, err = a.source.Categories(ctx, owner); return err })
	group.Go(func() (err error) { goals, err = a.source.Goals(ctx, owner); return err })
	if err := group.Wait(); err != nil {
		a.writeSourceError(w, r, err)
		return
	}
	document, err := report.OfMonth(month, view, goals, labels, a.today())
	if err != nil {
		a.writeSourceError(w, r, err)
		return
	}
	a.writeReport(w, r, document, fmt.Sprintf("fintrack-%s.pdf", month))
}

func (a *api) handleHistory(w http.ResponseWriter, r *http.Request, owner uuid.UUID) {
	var (
		history      *report.History
		transactions []report.Transaction
		labels       report.Labels
	)
	group, ctx := errgroup.WithContext(r.Context())
	group.Go(func() (err error) { history, err = a.source.History(ctx, owner); return err })
	group.Go(func() (err error) { transactions, err = a.source.Archived(ctx, owner); return err })
	group.Go(func() (err error) { labels, err = a.source.Categories(ctx, owner); return err })
	if err := group.Wait(); err != nil {
		a.writeSourceError(w, r, err)
		return
	}
	document := report.OfHistory(history, transactions, labels, a.today())
	a.writeReport(w, r, document, "fintrack-historico.pdf")
}

func (a *api) writeSourceError(w http.ResponseWriter, r *http.Request, cause error) {
	if hasLeft(r) {
		a.writeProblem(w, r, clientLeft)
		return
	}
	a.logger.WithContext(r.Context()).WithError(cause).Error("data of the report is missing")
	a.writeProblem(w, r, serviceUnavailable)
}

func (a *api) writeReport(
	w http.ResponseWriter,
	r *http.Request,
	document *report.Document,
	name string,
) {
	content, err := a.typesetter.PDF(r.Context(), report.Template, document)
	switch {
	case err != nil && hasLeft(r):
		a.writeProblem(w, r, clientLeft)
		return
	case errors.Is(err, typeset.ErrBusy):
		a.writeProblem(w, r, unavailable)
		return
	case err != nil:
		a.logger.WithContext(r.Context()).WithError(err).Error("typeset report")
		a.writeProblem(w, r, internalError)
		return
	}
	header := w.Header()
	header.Set("Content-Type", "application/pdf")
	header.Set("Content-Length", strconv.Itoa(len(content)))
	header.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	if _, err := w.Write(content); err != nil { //nolint:gosec // a PDF, sent as an attachment
		a.logger.WithContext(r.Context()).WithError(err).Warn("write report")
	}
}

// hasLeft tells whether the client gave up on the request, which stops
// everything that was being done for it.
func hasLeft(r *http.Request) bool {
	return errors.Is(r.Context().Err(), context.Canceled)
}
