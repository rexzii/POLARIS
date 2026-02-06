package execution

import (
	"context"
	"time"

	"github.com/polaris/decision-engine/internal/domain"
)

// ExecutionEngine interface
type ExecutionEngine interface {
	// ExecuteDecision executes a decision plan
	ExecuteDecision(ctx context.Context, decision *domain.Decision) (string, error)

	// GetExecutionStatus returns status of ongoing execution
	GetExecutionStatus(ctx context.Context, executionID string) (*ExecutionStatus, error)

	// RollbackExecution reverts a decision
	RollbackExecution(ctx context.Context, executionID string) error

	// GetExecutionLog returns execution details
	GetExecutionLog(ctx context.Context, executionID string) ([]*ExecutionLogEntry, error)
}

type ExecutionID = string

// ExecutionStatus shows execution progress
type ExecutionStatus struct {
	ExecutionID    string                `json:"execution_id"`
	DecisionID     string                `json:"decision_id"`
	Status         string                `json:"status"` // running, completed, failed, rolled_back
	StartTime      time.Time             `json:"start_time"`
	EndTime        *time.Time            `json:"end_time"`
	CompletedSteps int                   `json:"completed_steps"`
	TotalSteps     int                   `json:"total_steps"`
	CurrentStep    *domain.ExecutionStep `json:"current_step"`
	Progress       float64               `json:"progress"` // 0-1
	Errors         []string              `json:"errors"`
	HealthStatus   string                `json:"health_status"` // healthy, degraded, failed
	Metrics        map[string]float64    `json:"metrics"`
}

// ExecutionLogEntry logs execution progress
type ExecutionLogEntry struct {
	Timestamp   time.Time              `json:"timestamp"`
	ExecutionID string                 `json:"execution_id"`
	StepID      string                 `json:"step_id"`
	EventType   string                 `json:"event_type"` // started, completed, failed, retrying
	Message     string                 `json:"message"`
	Details     map[string]interface{} `json:"details"`
	Duration    time.Duration          `json:"duration"`
	Error       string                 `json:"error"`
	Metadata    map[string]string      `json:"metadata"`
}

// StepExecutor executes individual steps
type StepExecutor interface {
	// ExecuteStep runs a single step
	ExecuteStep(ctx context.Context, step *domain.ExecutionStep) (*StepExecutionResult, error)

	// VerifyStep verifies step succeeded as expected
	VerifyStep(ctx context.Context, step *domain.ExecutionStep, result *StepExecutionResult) error
}

// StepExecutionResult represents step outcome
type StepExecutionResult struct {
	StepID     string                 `json:"step_id"`
	Success    bool                   `json:"success"`
	Duration   time.Duration          `json:"duration"`
	Output     map[string]interface{} `json:"output"`
	Error      error                  `json:"-"`
	ErrorMsg   string                 `json:"error"`
	RetryCount int                    `json:"retry_count"`
	Idempotent bool                   `json:"idempotent"`
}

// RollbackExecutor handles decision rollback
type RollbackExecutor interface {
	// ExecuteRollback reverts the decision
	ExecuteRollback(ctx context.Context, decision *domain.Decision, executionLog []*ExecutionLogEntry) (*RollbackResult, error)

	// CanRollback checks if rollback is possible
	CanRollback(ctx context.Context, decision *domain.Decision) (bool, string, error)
}

// RollbackResult shows rollback outcome
type RollbackResult struct {
	ExecutionID         string
	RollbackStartTime   time.Time
	RollbackEndTime     time.Time
	Success             bool
	CompletedSteps      int
	FailedSteps         int
	StateRestored       bool
	Errors              []string
	CompensationApplied bool
}

// HealthCheckExecutor verifies decision success
type HealthCheckExecutor interface {
	// ExecuteHealthChecks runs all health checks
	ExecuteHealthChecks(ctx context.Context, decision *domain.Decision, plan *domain.HealthCheckPlan) (*HealthCheckResults, error)

	// MonitorHealth continuously monitors health
	MonitorHealth(ctx context.Context, decision *domain.Decision, plan *domain.HealthCheckPlan, duration time.Duration) (<-chan HealthCheckResults, error)
}

// HealthCheckResults shows health status
type HealthCheckResults struct {
	CheckName          string               `json:"check_name"`
	Timestamp          time.Time            `json:"timestamp"`
	Passed             int                  `json:"passed"`
	Failed             int                  `json:"failed"`
	SkippedNum         int                  `json:"skipped"`
	PassRate           float64              `json:"pass_rate"` // 0-1
	Details            []*HealthCheckDetail `json:"details"`
	OverallStatus      string               `json:"overall_status"` // healthy, degraded, unhealthy
	FailingChecks      []string             `json:"failing_checks"`
	RecommendedActions []string             `json:"recommended_actions"`
}

// HealthCheckDetail shows individual check
type HealthCheckDetail struct {
	CheckName string      `json:"check_name"`
	Passed    bool        `json:"passed"`
	Expected  interface{} `json:"expected"`
	Actual    interface{} `json:"actual"`
	Error     string      `json:"error"`
}

// DistributedCommandExecutor coordinates multi-service execution
type DistributedCommandExecutor interface {
	// ExecuteCommand sends command to service
	ExecuteCommand(ctx context.Context, service string, step *domain.ExecutionStep) (*CommandResult, error)

	// ExecuteCommandMultiple sends to multiple services
	ExecuteCommandMultiple(ctx context.Context, commands map[string]*domain.ExecutionStep) (map[string]*CommandResult, error)
}

// CommandResult shows command execution outcome
type CommandResult struct {
	CommandID string
	Service   string
	Status    string // success, failure, timeout
	Output    map[string]interface{}
	Error     string
	Duration  time.Duration
	Timestamp time.Time
}

// IdempotencyKeyManager prevents duplicate execution
type IdempotencyKeyManager interface {
	// GenerateIdempotencyKey creates unique execution key
	GenerateIdempotencyKey(ctx context.Context, decision *domain.Decision) (string, error)

	// CheckIdempotencyKey checks if command already executed
	CheckIdempotencyKey(ctx context.Context, key string) (alreadyExecuted bool, result *CommandResult, err error)

	// RecordExecution records successful execution
	RecordExecution(ctx context.Context, key string, result *CommandResult) error
}

// RateLimiter controls execution rate
type RateLimiter interface {
	// CanExecute checks if action can proceed
	CanExecute(ctx context.Context, tenantID string, actionType string) bool

	// RecordExecution records that action was executed
	RecordExecution(ctx context.Context, tenantID string, actionType string, cost int)

	// GetRemainingQuota returns unused quota
	GetRemainingQuota(ctx context.Context, tenantID string, actionType string) int
}

// PriorityScheduler schedules executions by priority
type PriorityScheduler interface {
	// Schedule adds execution to queue
	Schedule(ctx context.Context, decision *domain.Decision) error

	// GetNextExecution returns next execution to run
	GetNextExecution(ctx context.Context) (*domain.Decision, error)

	// GetQueueStats returns queue statistics
	GetQueueStats(ctx context.Context) *QueueStats
}

// QueueStats shows execution queue state
type QueueStats struct {
	QueueLength         int
	ImmediateCount      int
	HighPriorityCount   int
	NormalPriorityCount int
	LowPriorityCount    int
	EarliestOldest      time.Time
	AverageWaitTime     time.Duration
}
