package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/lachlancoding/advent-of-go/internal/solver"
	"github.com/lachlancoding/advent-of-go/pkg/aoc"
)

type runReq struct {
	Year  int    `json:"year"`
	Day   int    `json:"day"`
	Part  int    `json:"part"`
	Input string `json:"input,omitempty"`
}

type runResp struct {
	Answer     string `json:"answer"`
	Logs       string `json:"logs"`
	DurationMS int64  `json:"duration_ms"`
	Cached     bool   `json:"cached"`
}

type errorResp struct {
	Error string `json:"error"`
}

// NewMux wires the API endpoints.
func NewMux() *http.ServeMux {
	mux := http.NewServeMux()
	// GET /years
	mux.HandleFunc("/api/years", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeErr(w, http.StatusMethodNotAllowed, "GET only")
			return
		}
		writeJSON(w, http.StatusOK, solver.AvailableYears())
	})
	// GET /years/{year}/days
	mux.HandleFunc("/api/years/{year}/days", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeErr(w, http.StatusMethodNotAllowed, "GET only")
			return
		}

		p := strings.TrimPrefix(r.URL.Path, "/api/years/")
		print("p=", p, "\n")
		segs := strings.Split(strings.Trim(p, "/"), "/")
		print("segs", segs, "\n")
		if len(segs) != 2 || segs[1] != "days" {
			http.NotFound(w, r)
			return
		}
		year, err := strconv.Atoi(segs[0])
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid year")
			return
		}
		writeJSON(w, http.StatusOK, solver.AvailableDays(year))
	})
	// POST /run
	mux.HandleFunc("/api/run", handleRun)
	// GET /step?id=execution_id&step=step_number
	mux.HandleFunc("/api/step", handleStep)
	// GET /executions
	mux.HandleFunc("/api/executions", handleExecutions)
	// GET /input?year=YYYY&day=D
	mux.HandleFunc("/api/input", handleInput)
	// WebSocket endpoint
	hub := NewWebSocketHub()
	go hub.Run()
	StartJobStatusMonitor(hub)
	mux.HandleFunc("/ws", HandleWebSocket(hub))
	// Static web app at /
	mux.Handle("/", http.FileServer(http.Dir("web")))
	// Middlewares
	return with(mux, logRequests, cors)
}

func handleRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req runReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.Year == 0 || req.Day == 0 || req.Part == 0 {
		writeErr(w, http.StatusBadRequest, "year/day/part required")
		return
	}

	// fetch input if none provided
	input := req.Input
	if input == "" {
		in, err := aoc.FetchInput(r.Context(), req.Year, req.Day)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		input = in
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	// Use the new stateful execution
	exec, err := solver.RunStateful(ctx, req.Year, req.Day, req.Part, input)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	// Return execution info instead of just the answer
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"execution_id": exec.ID,
		"year":         exec.Year,
		"day":          exec.Day,
		"part":         exec.Part,
		"complete":     exec.IsComplete,
		"answer":       exec.Answer,
		"logs":         exec.Logs,
		"error":        exec.Error,
		"states_count": len(exec.States),
	})
}

func handleInput(w http.ResponseWriter, r *http.Request) {
	year, _ := strconv.Atoi(r.URL.Query().Get("year"))
	day, _ := strconv.Atoi(r.URL.Query().Get("day"))
	if year == 0 || day == 0 {
		writeErr(w, http.StatusBadRequest, "year/day required")
		return
	}
	in, err := aoc.FetchInput(r.Context(), year, day)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writePlain(w, http.StatusOK, in)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) { writeJSON(w, code, errorResp{Error: msg}) }

func handleStep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "GET only")
		return
	}

	execID := r.URL.Query().Get("id")
	if execID == "" {
		writeErr(w, http.StatusBadRequest, "execution id required")
		return
	}

	stepStr := r.URL.Query().Get("step")
	step := -1 // -1 means current step
	if stepStr != "" {
		var err error
		step, err = strconv.Atoi(stepStr)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid step number")
			return
		}
	}

	exec, exists := solver.GetExecution(execID)
	if !exists {
		writeErr(w, http.StatusNotFound, "execution not found")
		return
	}

	state := exec.GetState(step)
	if state == nil {
		writeErr(w, http.StatusNotFound, "step not found")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"execution_id": exec.ID,
		"step":         state.Step,
		"name":         state.Name,
		"data":         state.Data,
		"message":      state.Message,
		"complete":     exec.IsComplete,
		"total_states": len(exec.States),
	})
}

func handleExecutions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "GET only")
		return
	}

	executions := solver.ListExecutions()
	writeJSON(w, http.StatusOK, executions)
}

func writePlain(w http.ResponseWriter, code int, s string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(code)
	_, _ = w.Write([]byte(s))
}
