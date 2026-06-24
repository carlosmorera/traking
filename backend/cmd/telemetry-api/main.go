package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	agentadapter "github.com/carlos/fleet-monitoring/backend/internal/adapters/agent"
	httpadapter "github.com/carlos/fleet-monitoring/backend/internal/adapters/http"
	"github.com/carlos/fleet-monitoring/backend/internal/adapters/kafka"
	"github.com/carlos/fleet-monitoring/backend/internal/adapters/resilient"
	"github.com/carlos/fleet-monitoring/backend/internal/adapters/timescaledb"
	"github.com/carlos/fleet-monitoring/backend/internal/application"
	"github.com/carlos/fleet-monitoring/backend/internal/domain"
	"github.com/carlos/fleet-monitoring/backend/internal/ports"
	"github.com/tmc/langchaingo/llms/openai"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	repository, err := timescaledb.NewTelemetryRepository(ctx, timescaledb.Config{
		Host:     env("POSTGRES_HOST", "localhost"),
		Port:     env("POSTGRES_PORT", "5432"),
		Database: env("POSTGRES_DB", "fleet_monitoring"),
		User:     env("POSTGRES_USER", "fleet"),
		Password: env("POSTGRES_PASSWORD", "fleet"),
		SSLMode:  env("POSTGRES_SSLMODE", "disable"),
	})
	if err != nil {
		logger.Error("timescaledb connection failed", "error", err)
		os.Exit(1)
	}
	defer repository.Close()

	hub := httpadapter.NewTelemetryHub(512)
	resilientRepository := resilient.NewTelemetryRepository(repository)
	producer := kafka.NewTelemetryProducer(kafka.ProducerConfig{
		Brokers:         strings.Split(env("KAFKA_BROKERS", "localhost:9092"), ","),
		TelemetryTopic:  env("KAFKA_TELEMETRY_TOPIC", "vehicle.telemetry.v1"),
		DeadLetterTopic: env("KAFKA_TELEMETRY_DLQ_TOPIC", "vehicle.telemetry.dlq.v1"),
		AnalyticsTopic:  env("KAFKA_TELEMETRY_ANALYTICS_TOPIC", "vehicle.telemetry.analytics.v1"),
	})
	defer func() {
		if err := producer.Close(); err != nil {
			logger.Warn("kafka producer close failed", "error", err)
		}
	}()
	commandService := application.NewTelemetryCommandService(producer)
	alertPolicy := application.NewAlertPolicyService(domain.DefaultAlertPolicy())
	processor := application.NewTelemetryProcessor(resilientRepository, hub, logger).
		WithAnalytics(resilientRepository).
		WithAlerts(hub).
		WithAlertPolicy(alertPolicy)
	agent := newOperationalAgent(repository, logger)
	consumer := kafka.NewTelemetryConsumer(kafka.ConsumerConfig{
		Brokers: strings.Split(env("KAFKA_BROKERS", "localhost:9092"), ","),
		Topic:   env("KAFKA_TELEMETRY_TOPIC", "vehicle.telemetry.v1"),
		GroupID: env("KAFKA_CONSUMER_GROUP", "telemetry-api"),
	}, processor, producer, logger)
	outboxDispatcher := application.NewAnalyticsOutboxDispatcher(resilientRepository, producer, logger)
	readiness := application.NewReadinessService(2*time.Second, repository, producer, consumer)

	mux := http.NewServeMux()
	httpadapter.RegisterRoutes(mux, commandService, resilientRepository, resilientRepository, agent, alertPolicy, readiness, hub, logger)

	server := &http.Server{
		Addr:              env("HTTP_ADDR", ":8080"),
		Handler:           requestTimeout(cors(mux), 15*time.Second),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		if err := consumer.Run(ctx); err != nil {
			logger.Error("kafka consumer stopped", "error", err)
		}
	}()

	go func() {
		if err := outboxDispatcher.Run(ctx); err != nil && err != context.Canceled {
			logger.Error("analytics outbox dispatcher stopped", "error", err)
			stop()
		}
	}()

	go func() {
		logger.Info("http server listening", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("http server failed", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	hub.Close()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("http shutdown failed", "error", err)
	}
}

func newOperationalAgent(repository *timescaledb.TelemetryRepository, logger *slog.Logger) *application.OperationalAgent {
	deterministic := application.NewDeterministicPlanner()
	var planner ports.AgentPlanner = deterministic
	apiKey := strings.TrimSpace(os.Getenv("AGENT_LLM_API_KEY"))
	modelName := strings.TrimSpace(os.Getenv("AGENT_LLM_MODEL"))
	if apiKey == "" || modelName == "" {
		return application.NewOperationalAgentWithPlanner(planner, application.NewFleetQueryTool(repository, repository))
	}

	options := []openai.Option{
		openai.WithToken(apiKey),
		openai.WithModel(modelName),
		openai.WithResponseFormat(openai.ResponseFormatJSON),
	}
	if baseURL := strings.TrimSpace(os.Getenv("AGENT_LLM_BASE_URL")); baseURL != "" {
		options = append(options, openai.WithBaseURL(baseURL))
	}
	model, err := openai.New(options...)
	if err != nil {
		logger.Warn("LLM planner disabled", "error", err)
		return application.NewOperationalAgentWithPlanner(planner, application.NewFleetQueryTool(repository, repository))
	}
	planner = application.NewFallbackPlanner(agentadapter.NewOpenAIPlanner(model), deterministic)
	logger.Info("LLM planner enabled", "model", modelName)
	return application.NewOperationalAgentWithPlanner(planner, application.NewFleetQueryTool(repository, repository))
}

func env(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func requestTimeout(next http.Handler, timeout time.Duration) http.Handler {
	timed := http.TimeoutHandler(next, timeout, `{"error":"request_timeout"}`)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/telemetry/stream" {
			next.ServeHTTP(w, r)
			return
		}
		timed.ServeHTTP(w, r)
	})
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "content-type, last-event-id")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
