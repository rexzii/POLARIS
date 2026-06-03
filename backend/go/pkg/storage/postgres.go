package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/polaris/decision-engine/internal/domain"
	_ "github.com/lib/pq"
)

// PostgresStore implements domain stores using PostgreSQL
type PostgresStore struct {
	db *sql.DB
}

// NewPostgresStore creates a new PostgreSQL store
func NewPostgresStore(dataSourceName string) (*PostgresStore, error) {
	db, err := sql.Open("postgres", dataSourceName)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	store := &PostgresStore{db: db}

	// Initialize schema if needed
	if err := store.initializeSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return store, nil
}

// Close closes the database connection
func (s *PostgresStore) Close() error {
	return s.db.Close()
}

// initializeSchema creates tables if they don't exist
func (s *PostgresStore) initializeSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS signals (
		id VARCHAR PRIMARY KEY,
		type VARCHAR NOT NULL,
		source VARCHAR,
		tenant_id VARCHAR NOT NULL,
		data JSONB,
		metadata JSONB,
		timestamp TIMESTAMP,
		created_at TIMESTAMP DEFAULT NOW(),
		processed BOOLEAN DEFAULT FALSE
	);

	CREATE TABLE IF NOT EXISTS decisions (
		id VARCHAR PRIMARY KEY,
		tenant_id VARCHAR NOT NULL,
		request_id VARCHAR,
		decision_type VARCHAR NOT NULL,
		status VARCHAR NOT NULL,
		recommendation JSONB,
		confidence FLOAT,
		risk_score FLOAT,
		explanation JSONB,
		policies_applied TEXT[],
		policies_blocked TEXT[],
		execution_plan JSONB,
		executed_at TIMESTAMP,
		rolled_back_at TIMESTAMP,
		created_at TIMESTAMP DEFAULT NOW(),
		updated_at TIMESTAMP DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS policies (
		id VARCHAR PRIMARY KEY,
		tenant_id VARCHAR,
		name VARCHAR NOT NULL,
		type VARCHAR NOT NULL,
		enabled BOOLEAN DEFAULT TRUE,
		priority INT DEFAULT 0,
		conditions JSONB,
		actions JSONB,
		description TEXT,
		created_at TIMESTAMP DEFAULT NOW(),
		updated_at TIMESTAMP DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS execution_logs (
		id VARCHAR PRIMARY KEY,
		decision_id VARCHAR NOT NULL,
		step_id VARCHAR,
		service VARCHAR,
		action VARCHAR,
		status VARCHAR,
		output JSONB,
		error TEXT,
		duration_ms INT,
		created_at TIMESTAMP DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS user_states (
		tenant_id VARCHAR NOT NULL,
		user_id VARCHAR NOT NULL,
		state JSONB,
		updated_at TIMESTAMP DEFAULT NOW(),
		PRIMARY KEY (tenant_id, user_id)
	);

	CREATE TABLE IF NOT EXISTS system_states (
		tenant_id VARCHAR PRIMARY KEY,
		state JSONB,
		updated_at TIMESTAMP DEFAULT NOW()
	);

	-- Create indexes for performance
	CREATE INDEX IF NOT EXISTS idx_signals_tenant_type ON signals(tenant_id, type);
	CREATE INDEX IF NOT EXISTS idx_signals_timestamp ON signals(timestamp);
	CREATE INDEX IF NOT EXISTS idx_decisions_tenant ON decisions(tenant_id);
	CREATE INDEX IF NOT EXISTS idx_decisions_status ON decisions(status);
	CREATE INDEX IF NOT EXISTS idx_decisions_created_at ON decisions(created_at);
	CREATE INDEX IF NOT EXISTS idx_policies_tenant ON policies(tenant_id);
	CREATE INDEX IF NOT EXISTS idx_execution_logs_decision ON execution_logs(decision_id);
	`

	_, err := s.db.Exec(schema)
	return err
}

// SignalStore implementation

func (s *PostgresStore) SaveSignal(ctx context.Context, signal *domain.Signal) error {
	dataJSON, _ := json.Marshal(signal.Data)
	metadataJSON, _ := json.Marshal(signal.Metadata)

	query := `
		INSERT INTO signals (id, type, source, tenant_id, data, metadata, timestamp, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		ON CONFLICT (id) DO UPDATE SET
			data = EXCLUDED.data,
			metadata = EXCLUDED.metadata,
			timestamp = EXCLUDED.timestamp
	`

	_, err := s.db.ExecContext(ctx, query,
		signal.ID,
		signal.Type,
		signal.Source,
		signal.Tenant,
		dataJSON,
		metadataJSON,
		signal.Timestamp,
	)
	return err
}

func (s *PostgresStore) GetSignal(ctx context.Context, signalID string) (*domain.Signal, error) {
	query := `
		SELECT id, type, source, tenant_id, data, metadata, timestamp
		FROM signals WHERE id = $1
	`

	var signal domain.Signal
	var dataJSON, metadataJSON []byte

	err := s.db.QueryRowContext(ctx, query, signalID).Scan(
		&signal.ID,
		&signal.Type,
		&signal.Source,
		&signal.Tenant,
		&dataJSON,
		&metadataJSON,
		&signal.Timestamp,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("signal not found: %s", signalID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get signal: %w", err)
	}

	if len(dataJSON) > 0 {
		json.Unmarshal(dataJSON, &signal.Data)
	}
	if len(metadataJSON) > 0 {
		json.Unmarshal(metadataJSON, &signal.Metadata)
	}

	return &signal, nil
}

// DecisionStore implementation

func (s *PostgresStore) SaveDecision(ctx context.Context, decision *domain.Decision) error {
	recommendationJSON, _ := json.Marshal(decision.Recommendation)
	explanationJSON, _ := json.Marshal(decision.Explanation)
	executionPlanJSON, _ := json.Marshal(decision.ExecutionPlan)

	query := `
		INSERT INTO decisions (
			id, tenant_id, request_id, decision_type, status, recommendation,
			confidence, risk_score, explanation, policies_applied, policies_blocked,
			execution_plan, executed_at, rolled_back_at, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, NOW(), NOW())
		ON CONFLICT (id) DO UPDATE SET
			status = EXCLUDED.status,
			recommendation = EXCLUDED.recommendation,
			confidence = EXCLUDED.confidence,
			risk_score = EXCLUDED.risk_score,
			explanation = EXCLUDED.explanation,
			execution_plan = EXCLUDED.execution_plan,
			executed_at = EXCLUDED.executed_at,
			rolled_back_at = EXCLUDED.rolled_back_at,
			updated_at = NOW()
	`

	_, err := s.db.ExecContext(ctx, query,
		decision.ID,
		decision.Tenant,
		decision.RequestID,
		decision.DecisionType,
		string(decision.Status),
		recommendationJSON,
		decision.Confidence,
		decision.RiskScore,
		explanationJSON,
		decision.PoliciesApplied,
		decision.PoliciesBlocked,
		executionPlanJSON,
		decision.ExecutedAt,
		decision.RolledBackAt,
	)
	return err
}

func (s *PostgresStore) GetDecision(ctx context.Context, decisionID string) (*domain.Decision, error) {
	query := `
		SELECT id, tenant_id, request_id, decision_type, status, recommendation,
		       confidence, risk_score, explanation, policies_applied, policies_blocked,
		       execution_plan, executed_at, rolled_back_at, created_at
		FROM decisions WHERE id = $1
	`

	var decision domain.Decision
	var recommendationJSON, explanationJSON, executionPlanJSON []byte
	var status string

	err := s.db.QueryRowContext(ctx, query, decisionID).Scan(
		&decision.ID,
		&decision.Tenant,
		&decision.RequestID,
		&decision.DecisionType,
		&status,
		&recommendationJSON,
		&decision.Confidence,
		&decision.RiskScore,
		&explanationJSON,
		&decision.PoliciesApplied,
		&decision.PoliciesBlocked,
		&executionPlanJSON,
		&decision.ExecutedAt,
		&decision.RolledBackAt,
		&decision.Timestamp,
	)

	if err == sql.ErrNoRows {
		return nil, domain.NewDecisionError(domain.ErrNotFound, "decision not found", nil)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get decision: %w", err)
	}

	decision.Status = domain.DecisionStatus(status)

	if len(recommendationJSON) > 0 {
		json.Unmarshal(recommendationJSON, &decision.Recommendation)
	}
	if len(explanationJSON) > 0 {
		json.Unmarshal(explanationJSON, &decision.Explanation)
	}
	if len(executionPlanJSON) > 0 {
		json.Unmarshal(executionPlanJSON, &decision.ExecutionPlan)
	}

	return &decision, nil
}

// PolicyStore implementation

func (s *PostgresStore) SavePolicy(ctx context.Context, policy *domain.Policy) error {
	conditionsJSON, _ := json.Marshal(policy.Conditions)
	actionsJSON, _ := json.Marshal(policy.Actions)

	query := `
		INSERT INTO policies (id, tenant_id, name, type, enabled, priority, conditions, actions, description, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW())
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			type = EXCLUDED.type,
			enabled = EXCLUDED.enabled,
			priority = EXCLUDED.priority,
			conditions = EXCLUDED.conditions,
			actions = EXCLUDED.actions,
			description = EXCLUDED.description,
			updated_at = NOW()
	`

	_, err := s.db.ExecContext(ctx, query,
		policy.ID,
		policy.Tenant,
		policy.Name,
		policy.Type,
		policy.Enabled,
		policy.Priority,
		conditionsJSON,
		actionsJSON,
		policy.Description,
	)
	return err
}

func (s *PostgresStore) GetPolicy(ctx context.Context, policyID string) (*domain.Policy, error) {
	query := `
		SELECT id, tenant_id, name, type, enabled, priority, conditions, actions, description
		FROM policies WHERE id = $1
	`

	var policy domain.Policy
	var conditionsJSON, actionsJSON []byte

	err := s.db.QueryRowContext(ctx, query, policyID).Scan(
		&policy.ID,
		&policy.Tenant,
		&policy.Name,
		&policy.Type,
		&policy.Enabled,
		&policy.Priority,
		&conditionsJSON,
		&actionsJSON,
		&policy.Description,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("policy not found: %s", policyID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get policy: %w", err)
	}

	if len(conditionsJSON) > 0 {
		json.Unmarshal(conditionsJSON, &policy.Conditions)
	}
	if len(actionsJSON) > 0 {
		json.Unmarshal(actionsJSON, &policy.Actions)
	}

	return &policy, nil
}

func (s *PostgresStore) ListPolicies(ctx context.Context, tenantID, policyType string, enabledOnly bool) ([]*domain.Policy, error) {
	query := `
		SELECT id, tenant_id, name, type, enabled, priority, conditions, actions, description
		FROM policies WHERE tenant_id = $1 OR tenant_id IS NULL
	`
	args := []interface{}{tenantID}

	if policyType != "" {
		query += " AND type = $" + fmt.Sprintf("%d", len(args)+1)
		args = append(args, policyType)
	}

	if enabledOnly {
		query += " AND enabled = true"
	}

	query += " ORDER BY priority DESC"

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list policies: %w", err)
	}
	defer rows.Close()

	var policies []*domain.Policy
	for rows.Next() {
		var policy domain.Policy
		var conditionsJSON, actionsJSON []byte

		err := rows.Scan(
			&policy.ID,
			&policy.Tenant,
			&policy.Name,
			&policy.Type,
			&policy.Enabled,
			&policy.Priority,
			&conditionsJSON,
			&actionsJSON,
			&policy.Description,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan policy: %w", err)
		}

		if len(conditionsJSON) > 0 {
			json.Unmarshal(conditionsJSON, &policy.Conditions)
		}
		if len(actionsJSON) > 0 {
			json.Unmarshal(actionsJSON, &policy.Actions)
		}

		policies = append(policies, &policy)
	}

	return policies, rows.Err()
}

// ExecutionLogStore implementation

func (s *PostgresStore) LogExecution(ctx context.Context, logEntry map[string]interface{}) error {
	dataJSON, _ := json.Marshal(logEntry)

	query := `
		INSERT INTO execution_logs (decision_id, step_id, service, action, status, output, error, duration_ms, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
	`

	_, err := s.db.ExecContext(ctx, query,
		logEntry["decision_id"],
		logEntry["step_id"],
		logEntry["service"],
		logEntry["action"],
		logEntry["status"],
		dataJSON,
		logEntry["error"],
		int(logEntry["duration_ms"].(float64)),
	)
	return err
}

func (s *PostgresStore) GetExecutionLogs(ctx context.Context, decisionID string) ([]map[string]interface{}, error) {
	query := `
		SELECT output, created_at FROM execution_logs WHERE decision_id = $1 ORDER BY created_at ASC
	`

	rows, err := s.db.QueryContext(ctx, query, decisionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get execution logs: %w", err)
	}
	defer rows.Close()

	var logs []map[string]interface{}
	for rows.Next() {
		var outputJSON []byte
		var timestamp time.Time

		err := rows.Scan(&outputJSON, &timestamp)
		if err != nil {
			return nil, fmt.Errorf("failed to scan execution log: %w", err)
		}

		var log map[string]interface{}
		if len(outputJSON) > 0 {
			json.Unmarshal(outputJSON, &log)
		}
		log["timestamp"] = timestamp

		logs = append(logs, log)
	}

	return logs, rows.Err()
}

// StateStore implementation

func (s *PostgresStore) SaveUserState(ctx context.Context, tenantID, userID string, state map[string]interface{}) error {
	stateJSON, _ := json.Marshal(state)

	query := `
		INSERT INTO user_states (tenant_id, user_id, state, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (tenant_id, user_id) DO UPDATE SET
			state = EXCLUDED.state,
			updated_at = NOW()
	`

	_, err := s.db.ExecContext(ctx, query, tenantID, userID, stateJSON)
	return err
}

func (s *PostgresStore) GetUserState(ctx context.Context, tenantID, userID string) (map[string]interface{}, error) {
	query := `SELECT state FROM user_states WHERE tenant_id = $1 AND user_id = $2`

	var stateJSON []byte
	err := s.db.QueryRowContext(ctx, query, tenantID, userID).Scan(&stateJSON)

	if err == sql.ErrNoRows {
		return make(map[string]interface{}), nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user state: %w", err)
	}

	var state map[string]interface{}
	json.Unmarshal(stateJSON, &state)
	return state, nil
}

func (s *PostgresStore) SaveSystemState(ctx context.Context, tenantID string, state map[string]interface{}) error {
	stateJSON, _ := json.Marshal(state)

	query := `
		INSERT INTO system_states (tenant_id, state, updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (tenant_id) DO UPDATE SET
			state = EXCLUDED.state,
			updated_at = NOW()
	`

	_, err := s.db.ExecContext(ctx, query, tenantID, stateJSON)
	return err
}

func (s *PostgresStore) GetSystemState(ctx context.Context, tenantID string) (map[string]interface{}, error) {
	query := `SELECT state FROM system_states WHERE tenant_id = $1`

	var stateJSON []byte
	err := s.db.QueryRowContext(ctx, query, tenantID).Scan(&stateJSON)

	if err == sql.ErrNoRows {
		return make(map[string]interface{}), nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get system state: %w", err)
	}

	var state map[string]interface{}
	json.Unmarshal(stateJSON, &state)
	return state, nil
}

// Ensure PostgresStore implements all required interfaces
var (
	_ domain.SignalStore     = (*PostgresStore)(nil)
	_ domain.DecisionStore   = (*PostgresStore)(nil)
	_ domain.PolicyStore     = (*PostgresStore)(nil)
	_ domain.StateStore      = (*PostgresStore)(nil)
	_ domain.ExecutionLogStore = (*PostgresStore)(nil)
)
