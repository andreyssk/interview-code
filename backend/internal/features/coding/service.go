package coding

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/app/interview-prep/internal/core/config"
	"github.com/app/interview-prep/internal/core/domain"
	"github.com/app/interview-prep/internal/core/validation"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type taskLookup interface {
	TaskRunInfo(context.Context, string) (domain.TaskRunInfo, bool, error)
	SQLTaskRunInfo(context.Context, string) (string, *int, error)
}

type Service struct {
	repo  *repository
	tasks taskLookup
	sql   *sqlRepository
}

func New(pool *pgxpool.Pool, tasks taskLookup, sqlRunner *pgconn.Config) *Service {
	return &Service{repo: &repository{pool: pool}, tasks: tasks, sql: &sqlRepository{config: sqlRunner}}
}

const (
	buildTimeout = 30 * time.Second
	maxOutput    = 64 << 10
)

var (
	errMissingTests = errors.New("this task has no tests yet, so it cannot be submitted (running the code still works)")
	errSaveAttempt  = errors.New("could not save attempt")
)

type runSetupError struct{ error }

type runRequest struct {
	TaskSlug string  `json:"taskSlug"` // when set, the attempt is saved under this task
	Code     string  `json:"code"`     // user's solution (package main)
	Harness  string  `json:"harness"`  // optional extra file with main() that exercises the solution
	TestCode *string `json:"testCode"` // unsaved tests for an admin verifying a reference solution
	// TimeLimitSec is honored only for admins running without a task (verifying a solution in the task form).
	TimeLimitSec int `json:"timeLimitSec"`
	// DryRun runs the code and returns the output without recording an attempt (the editor's Run button; Submit records).
	DryRun bool `json:"dryRun"`
	// Stopwatch reading at submit time; stored only when the attempt passes.
	SolveTimeMs *int64 `json:"solveTimeMs"`
}

type runResponse struct {
	AttemptID  int64             `json:"attemptId,omitempty"`
	Status     string            `json:"status"` // passed | failed | compile | timeout
	OK         bool              `json:"ok"`
	Stage      string            `json:"stage"` // "build" or "run"
	Output     string            `json:"output"`
	ExitCode   int               `json:"exitCode"`
	TimedOut   bool              `json:"timedOut"`
	DurationMs int64             `json:"durationMs"`
	SQL        *domain.SQLResult `json:"sql,omitempty"`
	// TimeLimitSec is the run limit that applied, so a timeout can say how long the program was allowed.
	TimeLimitSec int `json:"timeLimitSec"`
}

func (s *Service) run(ctx context.Context, user domain.User, req runRequest) (runResponse, error) {
	// The task decides how long the program may run, and whether a submission is possible at all.
	limitSec := config.DefaultRunSeconds
	var testCode *string
	if req.TaskSlug != "" {
		info, found, err := s.tasks.TaskRunInfo(ctx, req.TaskSlug)
		if err != nil {
			return runResponse{}, fmt.Errorf("task run info: %w", err)
		}
		testCode = info.TestCode
		if found && info.TimeLimitSec != nil {
			limitSec = *info.TimeLimitSec
		}
		// A task without tests cannot be submitted: there is nothing to check the code against. A dry run (the editor's
		// Run) just executes the code and is always fine.
		if found && !info.HasTests && !req.DryRun {
			return runResponse{}, errMissingTests
		}
	} else if user.Role == "admin" {
		if req.TimeLimitSec > 0 {
			limitSec = req.TimeLimitSec
		}
		if req.TestCode != nil {
			if err := validation.GoTestCode(*req.TestCode); err != nil {
				return runResponse{}, domain.ValidationError(err.Error())
			}
			testCode = req.TestCode
		}
	}
	limitSec = max(1, min(limitSec, config.MaxRunSeconds))

	dir, err := os.MkdirTemp("", "gorun-*")
	if err != nil {
		return runResponse{}, runSetupError{err}
	}
	defer os.RemoveAll(dir)

	files := map[string]string{
		"go.mod":      "module sandbox\n\ngo 1.22\n",
		"solution.go": req.Code,
	}
	if testCode != nil {
		files["solution_test.go"] = *testCode
	} else if req.Harness != "" {
		files["harness.go"] = req.Harness
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			return runResponse{}, runSetupError{err}
		}
	}

	start := time.Now()
	resp := runResponse{Stage: "build", TimeLimitSec: limitSec}
	bin := filepath.Join(dir, "prog")

	buildArgs := []string{"build", "-o", bin, "."}
	var runArgs []string
	if testCode != nil {
		buildArgs = []string{"test", "-c", "-o", bin, "."}
		runArgs = []string{"-test.v"}
	}
	out, code, timedOut := execute(ctx, buildTimeout, dir, "go", buildArgs...)
	if code != 0 || timedOut {
		resp.Output, resp.ExitCode, resp.TimedOut = out, code, timedOut
	} else {
		resp.Stage = "run"
		resp.Output, resp.ExitCode, resp.TimedOut = execute(ctx, time.Duration(limitSec)*time.Second, dir, bin, runArgs...)
		resp.OK = resp.ExitCode == 0 && !resp.TimedOut
	}
	resp.DurationMs = time.Since(start).Milliseconds()
	resp.Status = statusOf(resp)

	if req.TaskSlug != "" && !req.DryRun {
		var solveTime *int64
		if resp.Status == "passed" && req.SolveTimeMs != nil && *req.SolveTimeMs >= 0 {
			solveTime = req.SolveTimeMs
		}
		saved, err := s.repo.AddAttempt(ctx, domain.Attempt{
			UserID:      user.ID,
			SolveTimeMs: solveTime,
			TaskSlug:    req.TaskSlug,
			Code:        req.Code,
			Status:      resp.Status,
			Output:      resp.Output,
			DurationMs:  int(resp.DurationMs),
		})
		if err != nil {
			log.Printf("save attempt: %v", err)
			return runResponse{}, errSaveAttempt
		}
		resp.AttemptID = saved.ID
	}
	return resp, nil
}

func statusOf(r runResponse) string {
	switch {
	case r.OK:
		return "passed"
	case r.TimedOut:
		return "timeout"
	case r.Stage == "build":
		return "compile"
	default:
		return "failed"
	}
}

// execute runs a command with a timeout and returns combined output, exit code and whether it timed out.
func execute(parent context.Context, timeout time.Duration, dir, name string, args ...string) (string, int, bool) {
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.WaitDelay = time.Second
	var buf limitedBuffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err := cmd.Run()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return buf.String(), -1, true
	}
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return buf.String(), ee.ExitCode(), false
		}
		return err.Error(), -1, false
	}
	return buf.String(), 0, false
}

// limitedBuffer keeps at most maxOutput bytes and drops the rest.
type limitedBuffer struct{ bytes.Buffer }

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if room := maxOutput - b.Len(); room > 0 {
		if len(p) > room {
			b.Buffer.Write(p[:room])
		} else {
			b.Buffer.Write(p)
		}
	}
	return len(p), nil
}

func (s *Service) addAttempt(ctx context.Context, a domain.Attempt) (domain.Attempt, error) {
	return s.repo.AddAttempt(ctx, a)
}

func (s *Service) stats(ctx context.Context, userID int64) ([]domain.TaskStats, error) {
	return s.repo.Stats(ctx, userID)
}

func (s *Service) addManualSolve(ctx context.Context, userID int64, slug, language string) error {
	return s.repo.AddManualSolve(ctx, userID, slug, language)
}

func (s *Service) attempts(ctx context.Context, userID int64, slug string, limit int) ([]domain.Attempt, error) {
	return s.repo.Attempts(ctx, userID, slug, limit)
}

func (s *Service) deleteAttempt(ctx context.Context, userID, id int64) error {
	return s.repo.DeleteAttempt(ctx, userID, id)
}

func (s *Service) clearSolveTime(ctx context.Context, userID, id int64) error {
	return s.repo.ClearSolveTime(ctx, userID, id)
}

func (s *Service) recordRecentTask(ctx context.Context, userID int64, slug string) error {
	return s.repo.RecordRecentTask(ctx, userID, slug)
}

func (s *Service) recentTasks(ctx context.Context, userID int64) ([]string, error) {
	return s.repo.RecentTasks(ctx, userID)
}

func (s *Service) clearRecentTasks(ctx context.Context, userID int64) error {
	return s.repo.ClearRecentTasks(ctx, userID)
}
