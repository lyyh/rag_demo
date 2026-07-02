package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPAddr              string
	DatabaseURL           string
	JWTSecret             string
	JWTIssuer             string
	JWTTTL                time.Duration
	AdminUsername         string
	AdminPassword         string
	DeepSeekAPIKey        string
	DeepSeekBaseURL       string
	DeepSeekModel         string
	DashScopeAPIKey       string
	DashScopeEmbeddingURL string
	EmbeddingModel        string
	EmbeddingDimension    int
	QAMaxDistance         float64
	RetrievalLimit        int
	QueryRewriteEnabled   bool
	QueryRewriteModel     string
	QueryRewriteTimeout   time.Duration
}

func Load() Config {
	loadDotenv()

	deepSeekModel := env("DEEPSEEK_MODEL", "deepseek-chat")

	return Config{
		HTTPAddr:              env("HTTP_ADDR", ":8080"),
		DatabaseURL:           env("DATABASE_URL", "postgres://anser:123456@localhost:5432/rag_demo?sslmode=disable"),
		JWTSecret:             env("JWT_SECRET", "dev-secret-change-me"),
		JWTIssuer:             env("JWT_ISSUER", "rag-demo"),
		JWTTTL:                durationEnv("JWT_TTL", 24*time.Hour),
		AdminUsername:         env("ADMIN_USERNAME", "admin"),
		AdminPassword:         env("ADMIN_PASSWORD", "admin123456"),
		DeepSeekAPIKey:        os.Getenv("DEEPSEEK_API_KEY"),
		DeepSeekBaseURL:       env("DEEPSEEK_BASE_URL", "https://api.deepseek.com"),
		DeepSeekModel:         deepSeekModel,
		DashScopeAPIKey:       os.Getenv("DASHSCOPE_API_KEY"),
		DashScopeEmbeddingURL: env("DASHSCOPE_EMBEDDING_URL", "https://dashscope.aliyuncs.com/compatible-mode/v1/embeddings"),
		EmbeddingModel:        env("EMBEDDING_MODEL", "text-embedding-v4"),
		EmbeddingDimension:    intEnv("EMBEDDING_DIMENSION", 1024),
		QAMaxDistance:         floatEnv("QA_MAX_DISTANCE", 0.35),
		RetrievalLimit:        intEnv("RETRIEVAL_LIMIT", 5),
		QueryRewriteEnabled:   boolEnv("QUERY_REWRITE_ENABLED", true),
		QueryRewriteModel:     env("QUERY_REWRITE_MODEL", deepSeekModel),
		QueryRewriteTimeout:   durationSecondsEnv("QUERY_REWRITE_TIMEOUT_SECONDS", 5*time.Second),
	}
}

func loadDotenv() {
	for _, path := range []string{".env", "backend/.env", "../.env", "../../.env"} {
		if _, err := os.Stat(path); err == nil {
			_ = godotenv.Load(path)
		}
	}
}

func env(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func intEnv(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func floatEnv(key string, fallback float64) float64 {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func boolEnv(key string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func durationSecondsEnv(key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	seconds, err := strconv.Atoi(value)
	if err != nil || seconds <= 0 {
		return fallback
	}
	return time.Duration(seconds) * time.Second
}
