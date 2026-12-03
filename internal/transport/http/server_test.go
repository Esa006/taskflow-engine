package httptransport

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Esa006/taskflow-engine/internal/jobs/domain"
	"github.com/Esa006/taskflow-engine/internal/jobs/service"
)

type fakePinger struct {
	err error
}

func (f fakePinger) Ping(context.Context) error {
	return f.err
}

type memoryRepo struct {
	jobs map[string]domain.Job
}

func (m *memoryRepo) Create(_ context.Context, job domain.Job) (domain.Job, error) {
	m.jobs[job.ID] = job
	return job, nil
}

func (m *memoryRepo) GetByID(_ context.Context, id string) (domain.Job, error) {
	job, ok := m.jobs[id]
	if !ok {
		return domain.Job{}, domain.ErrJobNotFound
	}
	return job, nil
}

func newTestRouter(db DBPinger) http.Handler {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo := &memoryRepo{jobs: make(map[string]domain.Job)}
	return NewRouter(log, service.New(repo), db)
}

func TestHealthEndpoint(t *testing.T) {
	t.Run("healthy with database", func(t *testing.T) {
		router := newTestRouter(fakePinger{})

		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}
		if got := rec.Header().Get("Content-Type"); got != "application/json" {
			t.Fatalf("expected Content-Type application/json, got %q", got)
		}

		var body healthResponse
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode response body: %v", err)
		}
		if body.Status != "ok" || body.Database != "up" {
			t.Fatalf("unexpected health body: %+v", body)
		}
	})

	t.Run("degraded when database ping fails", func(t *testing.T) {
		router := newTestRouter(fakePinger{err: errors.New("connection refused")})

		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("expected status 503, got %d", rec.Code)
		}
	})
}

func TestHealthMethodNotAllowed(t *testing.T) {
	router := newTestRouter(fakePinger{})

	req := httptest.NewRequest(http.MethodPost, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status 405, got %d", rec.Code)
	}
}

func TestCreateAndGetJobEndpoint(t *testing.T) {
	router := newTestRouter(fakePinger{})

	t.Run("valid create and get roundtrip", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(`{"type":"email.send","payload":{"to":"a@b.com"},"max_attempts":2}`))
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("expected status 201, got %d (%s)", rec.Code, rec.Body.String())
		}

		var created domain.Job
		if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if created.Type != "email.send" || created.Status != domain.StatusPending || created.MaxAttempts != 2 {
			t.Fatalf("unexpected created job: %+v", created)
		}

		getReq := httptest.NewRequest(http.MethodGet, "/jobs/"+created.ID, nil)
		getRec := httptest.NewRecorder()
		router.ServeHTTP(getRec, getReq)
		if getRec.Code != http.StatusOK {
			t.Fatalf("expected status 200 on GET /jobs/{id}, got %d", getRec.Code)
		}
	})

	t.Run("get missing job returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/jobs/job_missing", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected status 404, got %d", rec.Code)
		}
	})

	t.Run("unsupported content type", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "text/plain")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("expected status 415, got %d", rec.Code)
		}
	})

	t.Run("empty body", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(""))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400, got %d", rec.Code)
		}
	})

	t.Run("unknown field", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(`{"type":"email.send","payload":{},"extra":1}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400, got %d", rec.Code)
		}
	})

	t.Run("trailing json object", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(`{"type":"email.send","payload":{}}{"extra":1}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400, got %d", rec.Code)
		}
	})

	t.Run("field validation errors", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(`{"type":"","payload":"not-an-object","max_attempts":50}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400, got %d", rec.Code)
		}

		var got errorResponse
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("decode error response: %v", err)
		}
		if got.Error != "validation failed" {
			t.Fatalf("expected validation failed, got %q", got.Error)
		}
		for _, field := range []string{"type", "payload", "max_attempts"} {
			if _, ok := got.Details[field]; !ok {
				t.Fatalf("expected validation detail for %q, got %v", field, got.Details)
			}
		}
	})

	t.Run("oversized body", func(t *testing.T) {
		oversized := `{"type":"email.send","payload":{"data":"` + strings.Repeat("a", maxRequestBodyBytes+100) + `"}}`
		req := httptest.NewRequest(http.MethodPost, "/jobs", strings.NewReader(oversized))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("expected status 413, got %d", rec.Code)
		}
	})
}
