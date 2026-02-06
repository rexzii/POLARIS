package domain

import "fmt"

// DecisionError represents errors in decision making
type DecisionError struct {
	Code    string
	Message string
	Details map[string]interface{}
	Cause   error
}

func (e *DecisionError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Predefined error codes
const (
	ErrContextNotFound     = "CONTEXT_NOT_FOUND"
	ErrPolicyViolation    = "POLICY_VIOLATION"
	ErrInsufficientData   = "INSUFFICIENT_DATA"
	ErrExecutionFailed    = "EXECUTION_FAILED"
	ErrRollbackFailed     = "ROLLBACK_FAILED"
	ErrTimeoutExceeded    = "TIMEOUT_EXCEEDED"
	ErrInvalidSignal      = "INVALID_SIGNAL"
	ErrSchemaEvolution    = "SCHEMA_EVOLUTION"
	ErrLateArrival        = "LATE_ARRIVAL"
	ErrOutOfOrder         = "OUT_OF_ORDER"
	ErrTenantNotFound     = "TENANT_NOT_FOUND"
	ErrDataConflict       = "DATA_CONFLICT"
	ErrSimulationFailed   = "SIMULATION_FAILED"
)

// NewDecisionError creates a new decision error
func NewDecisionError(code, message string, cause error) *DecisionError {
	return &DecisionError{
		Code:    code,
		Message: message,
		Details: make(map[string]interface{}),
		Cause:   cause,
	}
}
