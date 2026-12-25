package source_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/AF2B/fintrack-domain/calendar"
	"github.com/AF2B/fintrack-domain/category"

	"github.com/AF2B/fintrack-reporting/internal/report"
	"github.com/AF2B/fintrack-reporting/internal/source"
)

func TestMonthAsksForTheOwner(t *testing.T) {
	owner := uuid.New()
	client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, owner.String(), r.Header.Get("X-Owner-ID"))
		assert.Equal(t, "/transactions?month=2026-04", r.URL.String())
		reply(t, w, `{"summary":{"income_cents":500},"transactions":[{"amount_cents":500,"direction":"entrada"}]}`)
	})
	month, err := calendar.ParseMonth("2026-04")
	require.NoError(t, err)

	view, err := client.Month(t.Context(), owner, month)

	require.NoError(t, err)
	require.EqualValues(t, 500, view.Summary.Income)
	require.Len(t, view.Transactions, 1)
}

func TestCategoriesKeepTheRemovedOnes(t *testing.T) {
	client := newClient(t, func(w http.ResponseWriter, _ *http.Request) {
		reply(t, w, `[{"id":"outro","label":"Outro","icon":"","removed":true}]`)
	})

	labels, err := client.Categories(t.Context(), uuid.New())

	require.NoError(t, err)
	require.Equal(t, "Outro", labels[category.Other])
}

func TestHistory(t *testing.T) {
	client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/archives/transactions" {
			reply(t, w, `[{"description":"Aluguel"}]`)
			return
		}
		assert.Equal(t, "/archives", r.URL.Path)
		reply(t, w, `{"count":1,"months":[{"month":"2026-03","accumulated_cents":7}]}`)
	})

	history, err := client.History(t.Context(), uuid.New())
	require.NoError(t, err)
	require.EqualValues(t, 7, history.Months[0].Accumulated)

	archived, err := client.Archived(t.Context(), uuid.New())
	require.NoError(t, err)
	require.Equal(t, "Aluguel", archived[0].Description)
}

func TestGoals(t *testing.T) {
	client := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/goals", r.URL.Path)
		reply(t, w, `{"goals":[{"name":"Carro","kind":"compra","deadline":null,"status":"overdue"}]}`)
	})

	goals, err := client.Goals(t.Context(), uuid.New())

	require.NoError(t, err)
	require.Equal(t, []report.Goal{{Name: "Carro", Kind: report.Purchase, Status: report.Overdue}}, goals)
}

func TestServiceThatFails(t *testing.T) {
	broken := map[string]http.HandlerFunc{
		"error":    func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) },
		"not json": func(w http.ResponseWriter, _ *http.Request) { reply(t, w, "<html>") },
	}
	for name, handler := range broken {
		t.Run(name, func(t *testing.T) {
			_, err := newClient(t, handler).Categories(t.Context(), uuid.New())
			require.ErrorIs(t, err, source.ErrUnavailable)
		})
	}
}

func newClient(t *testing.T, handler http.HandlerFunc) *source.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	address, err := url.Parse(server.URL)
	require.NoError(t, err)
	return source.New(address, address)
}

func reply(t *testing.T, w io.Writer, body string) {
	t.Helper()
	_, err := io.WriteString(w, body)
	assert.NoError(t, err)
}
