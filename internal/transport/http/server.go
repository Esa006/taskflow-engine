package httptransport

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/Esa006/taskflow-engine/internal/jobs/domain"
)

const maxRequestBodyBytes = 1 << 20 // 1 MiB

// JobService defines the job operations exposed over HTTP.
type JobService interface {
	CreateJob(ctx context.Context, input domain.CreateJobInput) (domain.Job, error)
	GetJob(ctx context.Context, id string) (domain.Job, error)
}

// DBPinger checks database reachability for health checks.
type DBPinger interface {
	Ping(ctx context.Context) error
}

type healthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database,omitempty"`
}

type errorResponse struct {
	Error   string            `json:"error"`
	Details map[string]string `json:"details,omitempty"`
}

// NewRouter registers HTTP endpoints and returns the root handler.
func NewRouter(log *slog.Logger, jobs JobService, db DBPinger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth(log, db))
	if jobs != nil {
		mux.HandleFunc("POST /jobs", handleCreateJob(log, jobs))
		mux.HandleFunc("GET /jobs/{id}", handleGetJob(log, jobs))
	}
	return mux
}

// NewServer constructs an HTTP server with safe default timeouts.
func NewServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func handleHealth(log *slog.Logger, db DBPinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp := healthResponse{Status: "ok"}
		if db != nil {
			pingCtx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
			defer cancel()

			if err := db.Ping(pingCtx); err != nil {
				if log != nil {
					log.Error("database health check failed", "error", err)
				}
				writeJSON(w, log, http.StatusServiceUnavailable, healthResponse{
					Status:   "degraded",
					Database: "down",
				})
				return
			}
			resp.Database = "up"
		}
		writeJSON(w, log, http.StatusOK, resp)
	}
}

func handleCreateJob(log *slog.Logger, jobs JobService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !isJSONContentType(r.Header.Get("Content-Type")) {
			writeJSON(w, log, http.StatusUnsupportedMediaType, errorResponse{
				Error: "Content-Type must be application/json",
			})
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)

		var input domain.CreateJobInput
		if err := decodeStrictJSON(r.Body, &input); err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				writeJSON(w, log, http.StatusRequestEntityTooLarge, errorResponse{
					Error: "request body too large",
				})
				return
			}
			writeJSON(w, log, http.StatusBadRequest, errorResponse{
				Error: err.Error(),
			})
			return
		}

		job, err := jobs.CreateJob(r.Context(), input)
		if err != nil {
			var valErr *domain.ValidationError
			if errors.As(err, &valErr) {
				writeJSON(w, log, http.StatusBadRequest, errorResponse{
					Error:   "validation failed",
					Details: valErr.Fields,
				})
				return
			}
			if log != nil {
				log.Error("failed to create job", "error", err)
			}
			writeJSON(w, log, http.StatusInternalServerError, errorResponse{
				Error: "internal server error",
			})
			return
		}

		writeJSON(w, log, http.StatusCreated, job)
	}
}

func handleGetJob(log *slog.Logger, jobs JobService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimSpace(r.PathValue("id"))
		if id == "" {
			writeJSON(w, log, http.StatusBadRequest, errorResponse{
				Error: "job id is required",
			})
			return
		}

		job, err := jobs.GetJob(r.Context(), id)
		if err != nil {
			if errors.Is(err, domain.ErrJobNotFound) {
				writeJSON(w, log, http.StatusNotFound, errorResponse{
					Error: "job not found",
				})
				return
			}
			if log != nil {
				log.Error("failed to fetch job", "id", id, "error", err)
			}
			writeJSON(w, log, http.StatusInternalServerError, errorResponse{
				Error: "internal server error",
			})
			return
		}

		writeJSON(w, log, http.StatusOK, job)
	}
}

func isJSONContentType(header string) bool {
	if strings.TrimSpace(header) == "" {
		return true
	}
	mediaType, _, err := mime.ParseMediaType(header)
	if err != nil {
		return false
	}
	return mediaType == "application/json"
}

func decodeStrictJSON(r io.Reader, dst any) error {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		var maxBytesErr *http.MaxBytesError
		switch {
		case errors.As(err, &maxBytesErr):
			return err
		case errors.Is(err, io.EOF):
			return errors.New("request body must not be empty")
		default:
			return errors.New("invalid JSON request body: " + err.Error())
		}
	}

	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain a single JSON object")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, log *slog.Logger, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(v); err != nil && log != nil {
		log.Error("failed to encode JSON response", "error", err)
	}
}
