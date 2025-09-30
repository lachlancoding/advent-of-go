package solver

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// StatefulFunc is the new signature for stateful solvers that can produce intermediate states.
type StatefulFunc func(ctx context.Context, input string) *Execution

// Execution represents a stateful solver execution with intermediate states.
type Execution struct {
	ID         string    `json:"id"`
	Year       int       `json:"year"`
	Day        int       `json:"day"`
	Part       int       `json:"part"`
	Input      string    `json:"input"`
	States     []State   `json:"states"`
	Current    int       `json:"current"`
	IsComplete bool      `json:"complete"`
	Answer     string    `json:"answer,omitempty"`
	Logs       string    `json:"logs,omitempty"`
	Error      string    `json:"error,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	mutex      sync.RWMutex
}

// State represents an intermediate state in the solver execution.
type State struct {
	Step    int                    `json:"step"`
	Name    string                 `json:"name"`
	Data    map[string]interface{} `json:"data"`
	Message string                 `json:"message,omitempty"`
}

// AddState adds a new intermediate state to the execution.
func (e *Execution) AddState(name string, data map[string]interface{}, message string) {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	state := State{
		Step:    len(e.States),
		Name:    name,
		Data:    data,
		Message: message,
	}
	e.States = append(e.States, state)
	e.Current = len(e.States) - 1
	e.UpdatedAt = time.Now()
}

// GetState returns the state at the given step, or the current state if step is -1.
func (e *Execution) GetState(step int) *State {
	e.mutex.RLock()
	defer e.mutex.RUnlock()

	if step == -1 {
		step = e.Current
	}
	if step < 0 || step >= len(e.States) {
		return nil
	}
	return &e.States[step]
}

// Complete marks the execution as complete with the final answer.
func (e *Execution) Complete(answer, logs string) {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	e.IsComplete = true
	e.Answer = answer
	e.Logs = logs
	e.UpdatedAt = time.Now()
}

// Fail marks the execution as failed with an error.
func (e *Execution) Fail(err error) {
	e.mutex.Lock()
	defer e.mutex.Unlock()

	e.IsComplete = true
	e.Error = err.Error()
	e.UpdatedAt = time.Now()
}

type key struct{ Year, Day, Part int }

var (
	registry   = make(map[key]StatefulFunc)
	executions = make(map[string]*Execution)
	execMutex  sync.RWMutex
	cache      = make(map[string]string)
)

// RegisterStateful registers a new stateful solver.
func RegisterStateful(year, day, part int, f StatefulFunc) {
	k := key{year, day, part}
	if _, exists := registry[k]; exists {
		panic(fmt.Sprintf("duplicate solver %v", k))
	}
	registry[k] = f
}

// Func is the legacy signature for simple solvers.
type Func func(ctx context.Context, input string) (answer string, logs string, err error)

// Register is kept for backward compatibility but now wraps the function in a stateful one.
func Register(year, day, part int, f Func) {
	RegisterStateful(year, day, part, func(ctx context.Context, input string) *Execution {
		exec := &Execution{
			ID:        fmt.Sprintf("%d-%d-%d-%d", year, day, part, time.Now().UnixNano()),
			Year:      year,
			Day:       day,
			Part:      part,
			Input:     input,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Execute the legacy function
		answer, logs, err := f(ctx, input)
		if err != nil {
			exec.Fail(err)
		} else {
			exec.Complete(answer, logs)
		}

		return exec
	})
}

func AvailableYears() []int {
	seen := map[int]bool{}
	for k := range registry {
		seen[k.Year] = true
	}
	years := make([]int, 0, len(seen))
	for y := range seen {
		years = append(years, y)
	}
	for i := 0; i < len(years); i++ {
		for j := i + 1; j < len(years); j++ {
			if years[j] < years[i] {
				years[i], years[j] = years[j], years[i]
			}
		}
	}
	return years
}

func AvailableDays(year int) []int {
	seen := map[int]bool{}
	for k := range registry {
		if k.Year == year {
			seen[k.Day] = true
		}
	}
	days := make([]int, 0, len(seen))
	for d := range seen {
		days = append(days, d)
	}
	for i := 0; i < len(days); i++ {
		for j := i + 1; j < len(days); j++ {
			if days[j] < days[i] {
				days[i], days[j] = days[j], days[i]
			}
		}
	}
	return days
}

// RunStateful executes a stateful solver and stores the execution.
func RunStateful(ctx context.Context, year, day, part int, input string) (*Execution, error) {
	k := key{year, day, part}
	f, ok := registry[k]
	if !ok {
		return nil, errors.New("solver not found")
	}

	// Check cache first
	ck := fmt.Sprintf("%d-%d-%d-%d", year, day, part, hash(input))
	if cachedExec, ok := cache[ck]; ok {
		// Return cached execution if available
		execMutex.RLock()
		if exec, exists := executions[cachedExec]; exists {
			execMutex.RUnlock()
			return exec, nil
		}
		execMutex.RUnlock()
	}

	// Create new execution
	exec := &Execution{
		ID:        fmt.Sprintf("%d-%d-%d-%d", year, day, part, time.Now().UnixNano()),
		Year:      year,
		Day:       day,
		Part:      part,
		Input:     input,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Store execution
	execMutex.Lock()
	executions[exec.ID] = exec
	execMutex.Unlock()

	// Execute solver in goroutine to allow for step-by-step access
	go func() {
		defer func() {
			if rec := recover(); rec != nil {
				exec.Fail(fmt.Errorf("panic: %v", rec))
			}
		}()

		result := f(ctx, input)
		if result != nil {
			// Copy states from the returned execution
			exec.mutex.Lock()
			exec.States = result.States
			exec.Current = result.Current
			exec.IsComplete = result.IsComplete
			exec.Answer = result.Answer
			exec.Logs = result.Logs
			exec.Error = result.Error
			exec.UpdatedAt = time.Now()
			exec.mutex.Unlock()
		}
	}()

	return exec, nil
}

// Run is kept for backward compatibility.
func Run(ctx context.Context, year, day, part int, input string) (answer, logs string, dur time.Duration, cached bool, err error) {
	exec, err := RunStateful(ctx, year, day, part, input)
	if err != nil {
		return "", "", 0, false, err
	}

	start := time.Now()

	// Wait for completion or timeout
	timeout := time.After(30 * time.Second)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			return "", "", time.Since(start), false, errors.New("execution timeout")
		case <-ticker.C:
			exec.mutex.RLock()
			complete := exec.IsComplete
			answer = exec.Answer
			logs = exec.Logs
			execErr := exec.Error
			exec.mutex.RUnlock()

			if complete {
				dur = time.Since(start)
				if execErr != "" {
					return "", logs, dur, false, errors.New(execErr)
				}
				return answer, logs, dur, false, nil
			}
		}
	}
}

// GetExecution retrieves an execution by ID.
func GetExecution(id string) (*Execution, bool) {
	execMutex.RLock()
	defer execMutex.RUnlock()
	exec, exists := executions[id]
	return exec, exists
}

// ListExecutions returns all stored executions.
func ListExecutions() []*Execution {
	execMutex.RLock()
	defer execMutex.RUnlock()

	execs := make([]*Execution, 0, len(executions))
	for _, exec := range executions {
		execs = append(execs, exec)
	}
	return execs
}

// tiny non-crypto hash for cache key
func hash(s string) int {
	var h int
	for i := 0; i < len(s); i++ {
		h = h*31 + int(s[i])
	}
	if h < 0 {
		h = -h
	}
	return h
}

// helpers
func Lines(s string) []string {
	ss := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	if len(ss) > 0 && ss[len(ss)-1] == "" {
		ss = ss[:len(ss)-1]
	}
	return ss
}
