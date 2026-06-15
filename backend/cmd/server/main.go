package main

import (
	"context"
	"log"
	"net/http"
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
	llmClient := llm.NewDeepSeekClient(cfg.DeepSeekAPIKey, cfg.DeepSeekBaseURL, cfg.DeepSeekModel)
	tokenService := auth.NewTokenService(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTTTL)
	ragService := rag.NewService(repository, embeddingClient, llmClient, cfg.QAMaxDistance, cfg.RetrievalLimit)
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
