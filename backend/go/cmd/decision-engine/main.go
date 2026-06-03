package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/polaris/decision-engine/internal/engine"
	ctx_engine "github.com/polaris/decision-engine/internal/context"
	"github.com/polaris/decision-engine/internal/domain"
	"github.com/polaris/decision-engine/internal/execution"
	"github.com/polaris/decision-engine/internal/explain"
	"github.com/polaris/decision-engine/internal/ingestion"
	"github.com/polaris/decision-engine/internal/policy"
	"github.com/polaris/decision-engine/pkg/kafka"
	"github.com/polaris/decision-engine/pkg/storage"
)

type Config struct {
	Port         string
	DatabaseURL  string
	RedisURL     string
	KafkaBrokers []string
	Environment  string
}

func loadConfig() *Config {
	port := flag.String("port", getEnv("PORT", "8080"), "Port to run the server on")
	dbURL := flag.String("db-url", getEnv("DB_URL", "postgresql://polaris:polaris_dev_password@localhost:5432/polaris"), "PostgreSQL connection URL")
	redisURL := flag.String("redis-url", getEnv("REDIS_URL", "localhost:6379"), "Redis connection URL")
	kafkaBrokers := flag.String("kafka-brokers", getEnv("KAFKA_BROKERS", "localhost:9092"), "Kafka brokers (comma-separated)")
	environment := flag.String("environment", getEnv("ENVIRONMENT", "development"), "Environment (development/staging/production)")

	flag.Parse()

	brokers := []string{"localhost:9092"}
	if *kafkaBrokers != "" {
		brokers = splitString(*kafkaBrokers, ",")
	}

	return &Config{
		Port:         *port,
		DatabaseURL:  *dbURL,
		RedisURL:     *redisURL,
		KafkaBrokers: brokers,
		Environment:  *environment,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func splitString(s, sep string) []string {
	var result []string
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i:i+len(sep)] == sep {
			if start < i {
				result = append(result, s[start:i])
			}
			start = i + len(sep)
			i = start - 1
		}
	}
	if len(result) == 0 {
		return []string{s}
	}
	return result
}

func main() {
	config := loadConfig()

	logger := log.New(os.Stdout, "[Polaris] ", log.LstdFlags|log.Lshortfile)
	logger.Printf("Starting Polaris Decision Engine in %s mode\n", config.Environment)
	logger.Printf("Configuration: Port=%s, DB=%s, Redis=%s, Kafka=%v\n",
		config.Port, config.DatabaseURL, config.RedisURL, config.KafkaBrokers)

	// Initialize PostgreSQL storage
	pgStore, err := storage.NewPostgresStore(config.DatabaseURL)
	if err != nil {
		logger.Fatalf("Failed to initialize PostgreSQL: %v", err)
	}
	defer pgStore.Close()
	logger.Println("✓ PostgreSQL connected")

	// Initialize Redis cache
	redisCache, err := storage.NewRedisCache(config.RedisURL)
	if err != nil {
		logger.Fatalf("Failed to initialize Redis: %v", err)
	}
	defer redisCache.Close()
	logger.Println("✓ Redis connected")

	// Initialize Kafka signal ingester
	kafkaIngester := kafka.NewKafkaSignalIngester(config.KafkaBrokers, "signals")
	defer kafkaIngester.Close()
	logger.Println("✓ Kafka ingester initialized")

	// Initialize engines
	contextEngine := ctx_engine.NewContextEngine(pgStore, redisCache, logger)
	truthEngine := ctx_engine.NewTruthEngine(pgStore, logger)
	policyEngine := policy.NewPolicyEngine(pgStore, logger)
	safetyGuard := policy.NewSafetyGuard()
	executionEngine := execution.NewExecutionEngine(pgStore, logger)
	explainEngine := explain.NewExplanationEngine(logger)

	logger.Println("✓ All engines initialized")

	// Create decision engine
	engineConfig := &engine.EngineConfig{
		DefaultConfidenceThreshold:  0.7,
		DefaultRiskThreshold:        0.8,
		SimulationEnabled:           true,
		DecisionTimeout:             5 * time.Second,
		ExecutionTimeout:            30 * time.Second,
		RollbackTimeout:             10 * time.Second,
		FailSafeMode:                config.Environment == "production",
		RequireHumanApprovalAboveRisk: 0.9,
		EnableDetailedLogging:       config.Environment != "production",
		EnableTracing:               true,
		TracingRatio:                0.1,
	}

	factory := &engine.EngineFactory{Config: engineConfig}
	decisionEngine, err := factory.CreateEngine(
		kafkaIngester,
		contextEngine,
		truthEngine,
		policyEngine,
		safetyGuard,
		executionEngine,
		explainEngine,
		pgStore,
		logger,
	)
	if err != nil {
		logger.Fatalf("Failed to create decision engine: %v", err)
	}
	logger.Println("✓ Decision engine created")

	// Start signal ingestion in background
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		signals, err := kafkaIngester.Stream(ctx)
		if err != nil {
			logger.Printf("Warning: failed to start signal stream: %v\n", err)
			return
		}
		logger.Println("✓ Signal ingestion started")

		for signal := range signals {
			req := &domain.DecisionRequest{
				ID:           fmt.Sprintf("auto_%d", time.Now().UnixNano()),
				TenantID:     signal.TenantID,
				SignalID:     signal.ID,
				DecisionType: detectDecisionType(signal),
				Urgent:       false,
				Metadata:     signal.Metadata,
			}
			go func(req *domain.DecisionRequest) {
				_, err := decisionEngine.MakeDecision(ctx, req)
				if err != nil {
					logger.Printf("Error processing signal %s: %v\n", req.SignalID, err)
				}
			}(req)
		}
	}()

	// Setup HTTP server for health checks and metrics
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"healthy","timestamp":"%s","environment":"%s"}`,
			time.Now().Format(time.RFC3339), config.Environment)
	})

	http.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"ready","timestamp":"%s"}`, time.Now().Format(time.RFC3339))
	})

	server := &http.Server{
		Addr:         ":" + config.Port,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Printf("Starting HTTP server on port %s\n", config.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("HTTP server failed: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Println("Shutting down...")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Printf("Server shutdown error: %v\n", err)
	}

	logger.Println("Polaris Decision Engine stopped")
}

func detectDecisionType(signal *domain.Signal) string {
	if signal.Type != "" {
		return signal.Type
	}
	if action, ok := signal.Data["action"]; ok {
		if actionStr, ok := action.(string); ok {
			return actionStr
		}
	}
	return "general"
}
