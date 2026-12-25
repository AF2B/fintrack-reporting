package httpapi_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/AF2B/fintrack-domain/calendar"

	"github.com/AF2B/fintrack-reporting/internal/report"
	"github.com/AF2B/fintrack-reporting/internal/typeset"
)

var errSource = errors.New("connection refused by 10.0.0.7")

type fakeSource struct{ err error }

func (s *fakeSource) Month(context.Context, uuid.UUID, calendar.Month) (*report.Month, error) {
	return &report.Month{}, s.err
}

func (*fakeSource) Categories(context.Context, uuid.UUID) (report.Labels, error) {
	return report.Labels{}, nil
}

func (s *fakeSource) History(context.Context, uuid.UUID) (*report.History, error) {
	return &report.History{}, s.err
}

func (*fakeSource) Archived(context.Context, uuid.UUID) ([]report.Transaction, error) {
	return nil, nil
}

func (*fakeSource) Goals(context.Context, uuid.UUID) ([]report.Goal, error) {
	return nil, nil
}

// fakeTypesetter writes the title instead of a PDF.
type fakeTypesetter struct{ err error }

func (f *fakeTypesetter) PDF(_ context.Context, _ string, data any) ([]byte, error) {
	document, isDocument := data.(*report.Document)
	if !isDocument {
		return nil, fmt.Errorf("unexpected data %T", data)
	}
	return []byte(document.Title), f.err
}

func today() calendar.Date {
	return calendar.Month{}.Day(1)
}

func TestMonthReport(t *testing.T) {
	response := newFixture().report(t, "/reports/months/2026-04", uuid.NewString())

	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "application/pdf", response.Header().Get("Content-Type"))
	require.Equal(t, "attachment; filename=fintrack-2026-04.pdf", response.Header().Get("Content-Disposition"))
	require.Equal(t, "Relatório de abril de 2026", response.Body.String())
}

func TestHistoryReport(t *testing.T) {
	response := newFixture().report(t, "/reports/history", uuid.NewString())

	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "attachment; filename=fintrack-historico.pdf", response.Header().Get("Content-Disposition"))
	require.Equal(t, "Relatório do histórico", response.Body.String())
}

func TestReportProblems(t *testing.T) {
	const path = "/reports/months/2026-04"
	owner := uuid.NewString()
	tests := map[string]struct {
		path, owner           string
		sourceErr, typesetErr error
		wantStatus            int
		wantCode              string
	}{
		"no owner":     {path, "", nil, nil, http.StatusUnauthorized, "unauthenticated"},
		"not a month":  {"/reports/months/abril", owner, nil, nil, http.StatusBadRequest, "invalid_request"},
		"no history":   {"/reports/history", owner, errSource, nil, http.StatusBadGateway, "service_unavailable"},
		"no data":      {path, owner, errSource, nil, http.StatusBadGateway, "service_unavailable"},
		"busy":         {path, owner, nil, typeset.ErrBusy, http.StatusServiceUnavailable, "unavailable"},
		"typst failed": {path, owner, nil, errSource, http.StatusInternalServerError, "internal_error"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			fixture := newFixture()
			fixture.source.err, fixture.typesetter.err = test.sourceErr, test.typesetErr

			response := fixture.report(t, test.path, test.owner)

			require.Equal(t, test.wantStatus, response.Code)
			require.Contains(t, response.Body.String(), `"`+test.wantCode+`"`)
			require.NotContains(t, response.Body.String(), "10.0.0.7")
		})
	}
}

func (f fixture) report(t *testing.T, path, owner string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody)
	request.Header.Set("X-Owner-ID", owner)
	f.handler.ServeHTTP(recorder, request)
	return recorder
}

func TestClientThatLeftIsNotAFailure(t *testing.T) {
	stopped := errors.New("typst failed: signal: killed")
	for name, fail := range map[string]func(fixture){
		"while reading the data": func(f fixture) { f.source.err = context.Canceled },
		"while typesetting":      func(f fixture) { f.typesetter.err = stopped },
		"while waiting its turn": func(f fixture) { f.typesetter.err = typeset.ErrBusy },
	} {
		t.Run(name, func(t *testing.T) {
			fixture := newFixture()
			fail(fixture)
			ctx, leave := context.WithCancel(t.Context())
			leave()
			request := httptest.NewRequestWithContext(ctx, http.MethodGet, "/reports/history", http.NoBody)
			request.Header.Set("X-Owner-ID", uuid.NewString())

			fixture.handler.ServeHTTP(httptest.NewRecorder(), request)

			require.Equal(t, []observation{{Route: "GET /reports/history", Status: 499}}, fixture.observer.observations)
			require.NotContains(t, fixture.logs.String(), `"level":"error"`)
		})
	}
}
