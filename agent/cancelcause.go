package agent

import (
	"context"
	"errors"
	"fmt"
)

// AbortCause names why an agent run's context was cancelled. Every cancellation
// site should attach one so the activity trace can report the real initiator.
type AbortCause struct {
	Code  string
	Short string
	Text  string
}

func (c *AbortCause) Error() string { return c.Text }

func cause(code, short, text string) *AbortCause {
	return &AbortCause{Code: code, Short: short, Text: text}
}

// Causef builds a cause that includes runtime-specific detail.
func Causef(code, short, format string, args ...any) *AbortCause {
	return &AbortCause{Code: code, Short: short, Text: fmt.Sprintf(format, args...)}
}

var (
	// Task-level execution context.
	AbortPausedByUser = cause("paused_by_user", "User paused the task",
		"The user paused the task via the task control API (POST /api/tasks/{id}/control, action=pause). The current Planner/Worker run was cancelled; in-flight intents return to frontier (open) and will be re-claimed and executed from the beginning after resuming")
	AbortPausedByOrchestrator = cause("paused_by_orchestrator", "Orchestrator agent paused the task",
		"The orchestrator agent called pause_task to pause this task. The current Planner/Worker run was cancelled; in-flight intents return to frontier (open) and will re-execute after resuming")
	AbortTaskDeleted = cause("task_deleted", "Task deleted",
		"The task is being deleted (DELETE /api/tasks/{id}); the deletion barrier cancelled all running Planner, Worker, and Main Agents for this task, and results from this run will no longer be used")
	AbortPausedOnReload = cause("paused_on_reload", "Backend restored the task's paused state",
		"On startup, the backend restored the task's paused state from the persisted database state. This run was cancelled; normally no agents are running during recovery")
	AbortGoalMet = cause("goal_met", "Planner determined the task goal is met",
		"The Planner determined the task goal was met and marked the task done, then cancelled any still-running Workers; those intents are marked stopped rather than failed")
	AbortSettleDrainTimeout = cause("settle_drain_timeout", "Task timeout settlement drain window exhausted",
		"After the task reached timeout, the engine waited for running Workers to wrap up gracefully, but the 90s drain grace period was insufficient so a hard cancellation was executed; intents are marked exhausted and facts/assets already written during wrap-up are preserved")

	// Per-work context.
	AbortKilledByPlanner = cause("killed_by_planner", "Planner terminated this intent",
		"The Planner called kill_work to actively terminate this intent, typically because the direction diverged or it no longer has value; the intent is marked stopped and will not be automatically re-claimed")
	AbortWorkPausedByUser = cause("work_paused_by_user", "User paused this Worker intent",
		"The user paused the running Worker. This call was cancelled and the intent moved to paused; all already-recorded intents, facts, findings, and activity logs are preserved, and it will re-execute from the beginning after resuming")
	AbortWorkCancelledByUser = cause("work_cancelled_by_user", "User deleted this Worker intent",
		"The user deleted the running Worker. This call was cancelled; once the Worker exits the write region, the server handles the intent according to the chosen deletion mode — soft delete only marks it deleted and preserves all outputs, while hard delete cascades to remove the intent and downstream nodes supported solely by it")
	AbortWorkFinished = cause("work_finished", "Worker finished normally and released context",
		"The Worker finished normally and the engine released its context resources in detachWork. This is not a run interruption; if it appears in an interruption message, cancellation and teardown raced")
	AbortPausedRaceGuard = cause("paused_race_guard", "Refused to start new run while task is paused",
		"While the task is paused, the engine refuses to issue a new execution context to prevent a race between claim and pause from starting a Worker; the claimed intent is returned to the frontier")

	// Main Agent and standalone conversation contexts.
	AbortChatStoppedByUser = cause("chat_stopped_by_user", "User stopped the current conversation turn",
		"The user clicked stop, actively aborting the current Main Agent or conversation agent turn. Already-generated activity logs are preserved and the next message can still be sent")
	AbortChatPausedWithTask = cause("chat_paused_with_task", "Task pause aborted the Main Agent conversation",
		"When the user paused the task, the running Main Agent conversation was cancelled concurrently. Already-generated activity logs are preserved; this turn will not be automatically replayed after resuming the task")
	AbortChatTurnFinished = cause("chat_turn_finished", "Conversation turn finished normally and released context",
		"The current conversation turn finished normally and the server is releasing its context resources. This is not a run interruption; if it appears in an interruption message, cancellation and teardown raced")

	// Process-level and per-run hard backstop.
	AbortShutdown = cause("shutdown", "Backend process is shutting down",
		"The backend process received SIGINT or SIGTERM and is restarting, updating, or shutting down. All running agents are cancelled; any leftover running intents after restart will be reset to open and re-executed")
	AbortRunHardTimeout = cause("run_hard_timeout", "Per-run hard timeout backstop triggered",
		"A single run exceeded the soft wall-clock budget plus extra grace period, indicating a model request or tool did not return for a long time and prevented normal turn-boundary wrap-up. Inspect the last unreturned tool call before interruption")
)

// AbortReason resolves the named cause attached to a cancelled run context.
func AbortReason(ctx context.Context) (code, short, text string, ok bool) {
	c := context.Cause(ctx)
	if c == nil {
		return "", "", "", false
	}
	var ac *AbortCause
	if errors.As(c, &ac) {
		return ac.Code, ac.Short, ac.Text, true
	}
	switch {
	case errors.Is(c, context.DeadlineExceeded):
		return "deadline_exceeded", "Upstream context reached deadline",
			"Upstream context reached deadline without a named cause attached via WithTimeoutCause: " + c.Error(), true
	case errors.Is(c, context.Canceled):
		return "canceled_no_cause", "Caller did not attach a named cancellation cause",
			"Upstream context was cancelled without a named cause attached via context.WithCancelCause; register a cause in agent/cancelcause.go and wire it at the cancellation site", true
	default:
		return "other", firstLine(c.Error(), 80), c.Error(), true
	}
}
