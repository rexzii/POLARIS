package ingestion

import (
	"context"
	"encoding/json"
	"time"

	"github.com/polaris/decision-engine/internal/domain"
)

// SignalValidator interface for validation logic
type SignalValidator interface {
	Validate(ctx context.Context, signal *domain.Signal) error
	ValidateSchema(ctx context.Context, signal *domain.Signal) error
	HandleLateArrival(ctx context.Context, signal *domain.Signal) error
	HandleOutOfOrder(ctx context.Context, signal *domain.Signal) error
}

// SignalProcessor interface
type SignalProcessor interface {
	// Process handles incoming signal
	Process(ctx context.Context, signal *domain.Signal) error
	
	// Enrich adds computed fields to signal
	Enrich(ctx context.Context, signal *domain.Signal) error
	
	// Deduplicate removes duplicate signals
	Deduplicate(ctx context.Context, signal *domain.Signal) (isDuplicate bool, err error)
}

// SignalIngester interface
type SignalIngester interface {
	// IngestSignal receives a new signal
	IngestSignal(ctx context.Context, signal *domain.Signal) error
	
	// IngestBatch receives multiple signals
	IngestBatch(ctx context.Context, signals []*domain.Signal) error
	
	// Stream returns channel for streaming signals
	Stream(ctx context.Context) (<-chan *domain.Signal, error)
	
	// Close gracefully shuts down ingester
	Close() error
}

// SignalStore interface for persistence
type SignalStore interface {
	// SaveSignal persists a signal
	SaveSignal(ctx context.Context, signal *domain.Signal) error
	
	// SaveSignal persists multiple signals
	SaveSignalBatch(ctx context.Context, signals []*domain.Signal) error
	
	// GetSignal retrieves signal by ID
	GetSignal(ctx context.Context, signalID string) (*domain.Signal, error)
	
	// GetSignalsByTenant retrieves signals for a tenant in time range
	GetSignalsByTenant(ctx context.Context, tenantID string, from, to time.Time, limit int) ([]*domain.Signal, error)
	
	// GetSignalsByType retrieves signals of specific type
	GetSignalsByType(ctx context.Context, signalType string, from, to time.Time, limit int) ([]*domain.Signal, error)
}

// SchemaRegistry manages signal schema versioning
type SchemaRegistry interface {
	// RegisterSchema registers a new schema version
	RegisterSchema(ctx context.Context, signalType string, version int, schema interface{}) error
	
	// GetSchema retrieves schema
	GetSchema(ctx context.Context, signalType string, version int) (interface{}, error)
	
	// ValidateAgainstSchema validates signal against schema
	ValidateAgainstSchema(ctx context.Context, signal *domain.Signal) error
	
	// GetLatestVersion returns latest schema version
	GetLatestVersion(ctx context.Context, signalType string) (int, error)
}

// LateArrivalHandler handles late-arriving signals
type LateArrivalHandler struct {
	MaxLatenessWindow time.Duration
	LateArrivalStore  SignalStore
}

// OutOfOrderHandler handles out-of-order signals
type OutOfOrderHandler struct {
	ReorderBuffer     *ReorderBuffer
	OrderingTimeout   time.Duration
	EnableReordering  bool
}

// ReorderBuffer buffers signals for reordering
type ReorderBuffer struct {
	Buffer map[string]*domain.Signal
	MaxSize int
	FlushInterval time.Duration
}

// Payload parsing utilities
func ParseSignalPayload(data string, target interface{}) error {
	return json.Unmarshal([]byte(data), target)
}

// BackpressureHandler manages backpressure from upstream
type BackpressureHandler struct {
	MaxQueueSize  int
	DropPolicy    string // drop_oldest, drop_newest, block
	CurrentSize   int
}

func (h *BackpressureHandler) CanAccept() bool {
	return h.CurrentSize < h.MaxQueueSize
}

func (h *BackpressureHandler) RecordSignal() {
	h.CurrentSize++
}

func (h *BackpressureHandler) RemoveSignal() {
	if h.CurrentSize > 0 {
		h.CurrentSize--
	}
}
