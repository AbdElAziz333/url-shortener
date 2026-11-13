package resolve

import (
	"context"
	"errors"
	"fmt"
	"io"
	"testing"

	sqlcgen "aziz.dev/redirect/internal/postgres/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/sirupsen/logrus"
)

func TestMain(m *testing.M) {
	// Keep test output clean; the service logs on every failure path.
	logrus.SetOutput(io.Discard)
	m.Run()
}

// mockQuerier embeds the generated interface so we only implement the methods
// this service uses. Calling any other method panics (nil interface), which
// is what we want: it flags unexpected queries.
type mockQuerier struct {
	sqlcgen.Querier

	incrementFn func(ctx context.Context, code string) (string, error)
	findFn      func(ctx context.Context, code string) (sqlcgen.FindByCodeRow, error) // adjust type, see note

	incrementCalls int
	findCalls      int
	gotCodes       []string
}

func (m *mockQuerier) IncrementClickAndResolve(ctx context.Context, code string) (string, error) {
	m.incrementCalls++
	m.gotCodes = append(m.gotCodes, code)
	return m.incrementFn(ctx, code)
}

func (m *mockQuerier) FindByCode(ctx context.Context, code string) (sqlcgen.FindByCodeRow, error) {
	m.findCalls++
	m.gotCodes = append(m.gotCodes, code)
	return m.findFn(ctx, code)
}

func TestResolveCode(t *testing.T) {
	errBoom := errors.New("connection reset")

	tests := []struct {
		name string
		code string

		incrementURL string
		incrementErr error
		findErr      error

		wantDto       *Dto
		wantErrIs     error // checked with errors.Is
		wantErrNotIs  []error
		wantFindCalls int
	}{
		{
			name:          "success returns destination without second lookup",
			code:          "abc123",
			incrementURL:  "https://example.com/long",
			wantDto:       &Dto{Code: "abc123", OriginalURL: "https://example.com/long"},
			wantFindCalls: 0,
		},
		{
			name:          "no rows updated and lookup finds link -> inactive",
			code:          "expired",
			incrementErr:  pgx.ErrNoRows,
			findErr:       nil,
			wantErrIs:     ErrLinkInactive,
			wantErrNotIs:  []error{ErrNotFound},
			wantFindCalls: 1,
		},
		{
			name:          "no rows updated and lookup finds nothing -> not found",
			code:          "missing",
			incrementErr:  pgx.ErrNoRows,
			findErr:       pgx.ErrNoRows,
			wantErrIs:     ErrNotFound,
			wantErrNotIs:  []error{ErrLinkInactive},
			wantFindCalls: 1,
		},
		{
			name:          "wrapped pgx.ErrNoRows from increment is still detected",
			code:          "wrapped",
			incrementErr:  fmt.Errorf("driver: %w", pgx.ErrNoRows),
			findErr:       fmt.Errorf("driver: %w", pgx.ErrNoRows),
			wantErrIs:     ErrNotFound,
			wantFindCalls: 1,
		},
		{
			name:          "unexpected increment error is wrapped and skips lookup",
			code:          "dberr",
			incrementErr:  errBoom,
			wantErrIs:     errBoom,
			wantErrNotIs:  []error{ErrNotFound, ErrLinkInactive},
			wantFindCalls: 0,
		},
		{
			name:          "unexpected lookup error is wrapped, not mapped to a sentinel",
			code:          "lookuperr",
			incrementErr:  pgx.ErrNoRows,
			findErr:       errBoom,
			wantErrIs:     errBoom,
			wantErrNotIs:  []error{ErrNotFound, ErrLinkInactive},
			wantFindCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := &mockQuerier{
				incrementFn: func(context.Context, string) (string, error) {
					return tt.incrementURL, tt.incrementErr
				},
				findFn: func(context.Context, string) (sqlcgen.FindByCodeRow, error) {
					return sqlcgen.FindByCodeRow{}, tt.findErr
				},
			}
			svc := NewService(q)

			got, err := svc.ResolveCode(context.Background(), tt.code)

			// Error expectations.
			if tt.wantErrIs == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			} else {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tt.wantErrIs)
				}
				if !errors.Is(err, tt.wantErrIs) {
					t.Errorf("errors.Is(err, %v) = false; err = %v", tt.wantErrIs, err)
				}
				for _, not := range tt.wantErrNotIs {
					if errors.Is(err, not) {
						t.Errorf("error should not match %v; err = %v", not, err)
					}
				}
				if got != nil {
					t.Errorf("expected nil Dto on error, got %+v", got)
				}
			}

			// Result expectations.
			if tt.wantDto != nil {
				if got == nil {
					t.Fatal("expected Dto, got nil")
				}
				if *got != *tt.wantDto {
					t.Errorf("Dto = %+v, want %+v", *got, *tt.wantDto)
				}
			}

			// Query-count expectations.
			if q.incrementCalls != 1 {
				t.Errorf("IncrementClickAndResolve calls = %d, want 1", q.incrementCalls)
			}
			if q.findCalls != tt.wantFindCalls {
				t.Errorf("FindByCode calls = %d, want %d", q.findCalls, tt.wantFindCalls)
			}
			for _, c := range q.gotCodes {
				if c != tt.code {
					t.Errorf("querier received code %q, want %q", c, tt.code)
				}
			}
		})
	}
}

func TestResolveCode_PropagatesContext(t *testing.T) {
	type ctxKey struct{}
	ctx := context.WithValue(context.Background(), ctxKey{}, "marker")

	var incrementCtx, findCtx context.Context
	q := &mockQuerier{
		incrementFn: func(c context.Context, _ string) (string, error) {
			incrementCtx = c
			return "", pgx.ErrNoRows
		},
		findFn: func(c context.Context, _ string) (sqlcgen.FindByCodeRow, error) {
			findCtx = c
			return sqlcgen.FindByCodeRow{}, nil
		},
	}

	_, _ = NewService(q).ResolveCode(ctx, "x")

	for name, c := range map[string]context.Context{"increment": incrementCtx, "find": findCtx} {
		if c == nil || c.Value(ctxKey{}) != "marker" {
			t.Errorf("%s query did not receive the caller's context", name)
		}
	}
}