// Package source reads what the other services keep about a person.
package source

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/google/uuid"

	"github.com/AF2B/fintrack-domain/calendar"
	"github.com/AF2B/fintrack-domain/category"

	"github.com/AF2B/fintrack-reporting/internal/logging"
	"github.com/AF2B/fintrack-reporting/internal/report"
)

const (
	ownerHeader     = "X-Owner-ID"
	requestIDHeader = "X-Request-ID"

	requestTimeout   = 10 * time.Second
	maxResponseBytes = 32 << 20
)

// ErrUnavailable reports that a service did not give a usable answer.
var ErrUnavailable = errors.New("service is unavailable")

// Client reads the services; build it with [New].
type Client struct {
	ledger *url.URL
	goals  *url.URL
	http   *http.Client
}

// New builds a client.
//
// Parameters:
//   - ledger: where the ledger answers, such as "http://ledger:8081"
//   - goals: where the goals service answers
func New(ledger, goals *url.URL) *Client {
	return &Client{ledger: ledger, goals: goals, http: &http.Client{Timeout: requestTimeout}}
}

// Month returns the entries and the totals of a month.
func (c *Client) Month(ctx context.Context, owner uuid.UUID, month calendar.Month) (*report.Month, error) {
	address := c.ledger.JoinPath("transactions")
	address.RawQuery = url.Values{"month": {month.String()}}.Encode()
	return get[*report.Month](ctx, c, owner, address)
}

// History returns the comparison between everything that was archived.
func (c *Client) History(ctx context.Context, owner uuid.UUID) (*report.History, error) {
	return get[*report.History](ctx, c, owner, c.ledger.JoinPath("archives"))
}

// Archived returns every archived entry.
func (c *Client) Archived(ctx context.Context, owner uuid.UUID) ([]report.Transaction, error) {
	return get[[]report.Transaction](ctx, c, owner, c.ledger.JoinPath("archives", "transactions"))
}

// Categories returns the label of every category, the removed ones included.
func (c *Client) Categories(ctx context.Context, owner uuid.UUID) (report.Labels, error) {
	categories, err := get[[]category.Info](ctx, c, owner, c.ledger.JoinPath("categories"))
	if err != nil {
		return nil, err
	}
	labels := make(report.Labels, len(categories))
	for _, item := range categories {
		labels[item.ID] = item.Label
	}
	return labels, nil
}

// Goals returns every goal of the owner.
func (c *Client) Goals(ctx context.Context, owner uuid.UUID) ([]report.Goal, error) {
	view, err := get[struct {
		Goals []report.Goal `json:"goals"`
	}](ctx, c, owner, c.goals.JoinPath("goals"))
	return view.Goals, err
}

func get[T any](
	ctx context.Context,
	c *Client,
	owner uuid.UUID,
	address *url.URL,
) (body T, err error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address.String(), http.NoBody)
	if err != nil {
		return body, fmt.Errorf("build request: %w", err)
	}
	request.Header.Set(ownerHeader, owner.String())
	request.Header.Set(requestIDHeader, logging.RequestID(ctx))

	response, err := c.http.Do(request)
	if err != nil {
		return body, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if response.StatusCode != http.StatusOK {
		return body, fmt.Errorf("%w: status %d", ErrUnavailable, response.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxResponseBytes)).Decode(&body); err != nil {
		return body, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	return body, nil
}
