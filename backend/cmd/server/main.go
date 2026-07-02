package main

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"rag-demo/backend/internal/auth"
	"rag-demo/backend/internal/config"
	"rag-demo/backend/internal/embedding"
	"rag-demo/backend/internal/httpapi"
	"rag-demo/backend/internal/llm"
	"rag-demo/backend/internal/rag"
	"rag-demo/backend/internal/review"
	"rag-demo/backend/internal/store"
)

func main() {
	cfg := config.Load()
	warnMissingModelKeys(cfg)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	repository, err := store.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	if err := repository.Migrate(ctx); err != nil {
		log.Fatalf("migrate database: %v", err)
	}
	if err := repository.EnsureAdmin(ctx, cfg.AdminUsername, cfg.AdminPassword); err != nil {
		log.Fatalf("ensure admin: %v", err)
	}

	embeddingClient := embedding.NewDashScopeClient(
		cfg.DashScopeAPIKey,
		cfg.DashScopeEmbeddingURL,
		cfg.EmbeddingModel,
		cfg.EmbeddingDimension,
	)
	llmClient := llm.NewDeepSeekClientWithRewrite(
		cfg.DeepSeekAPIKey,
		cfg.DeepSeekBaseURL,
		cfg.DeepSeekModel,
		cfg.QueryRewriteModel,
		cfg.QueryRewriteTimeout,
	)
	tokenService := auth.NewTokenService(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTTTL)
	ragService := rag.NewServiceWithOptions(repository, embeddingClient, llmClient, rag.Options{
		QAMaxDistance:       cfg.QAMaxDistance,
		RetrievalLimit:      cfg.RetrievalLimit,
		QueryRewriteEnabled: cfg.QueryRewriteEnabled,
	})
	reviewService := review.NewService(repository, embeddingClient, llmClient)

	server := http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpapi.NewRouter(repository, tokenService, embeddingClient, ragService, reviewService),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("server listening on %s", cfg.HTTPAddr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listen: %v", err)
	}
}

func warnMissingModelKeys(cfg config.Config) {
	if strings.TrimSpace(cfg.DashScopeAPIKey) == "" {
		log.Print("warning: DASHSCOPE_API_KEY is empty; question answering and Markdown document ingestion will fail until backend/.env or the process environment provides it")
	}
	if strings.TrimSpace(cfg.DeepSeekAPIKey) == "" {
		log.Print("warning: DEEPSEEK_API_KEY is empty; question answering and conversation crystallization will fail until backend/.env or the process environment provides it")
	}
}
