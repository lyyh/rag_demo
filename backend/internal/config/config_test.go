package config

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadReadsBackendEnvFromRepoRoot(t *testing.T) {
	repoRoot := writeBackendEnv(t, "deepseek-from-backend", "dashscope-from-backend")
	t.Chdir(repoRoot)
	unsetEnv(t, "DEEPSEEK_API_KEY", "DASHSCOPE_API_KEY")

	cfg := Load()

	if cfg.DeepSeekAPIKey != "deepseek-from-backend" {
		t.Fatalf("DeepSeekAPIKey = %q", cfg.DeepSeekAPIKey)
	}
	if cfg.DashScopeAPIKey != "dashscope-from-backend" {
		t.Fatalf("DashScopeAPIKey = %q", cfg.DashScopeAPIKey)
	}
}

func TestLoadReadsBackendEnvFromBackendDirectory(t *testing.T) {
	repoRoot := writeBackendEnv(t, "deepseek-from-backend-dir", "dashscope-from-backend-dir")
	t.Chdir(filepath.Join(repoRoot, "backend"))
	unsetEnv(t, "DEEPSEEK_API_KEY", "DASHSCOPE_API_KEY")

	cfg := Load()

	if cfg.DeepSeekAPIKey != "deepseek-from-backend-dir" {
		t.Fatalf("DeepSeekAPIKey = %q", cfg.DeepSeekAPIKey)
	}
	if cfg.DashScopeAPIKey != "dashscope-from-backend-dir" {
		t.Fatalf("DashScopeAPIKey = %q", cfg.DashScopeAPIKey)
	}
}

func TestLoadReadsBackendEnvFromServerDirectory(t *testing.T) {
	repoRoot := writeBackendEnv(t, "deepseek-from-server-dir", "dashscope-from-server-dir")
	serverDir := filepath.Join(repoRoot, "backend", "cmd", "server")
	if err := os.MkdirAll(serverDir, 0o755); err != nil {
		t.Fatalf("make server dir: %v", err)
	}
	t.Chdir(serverDir)
	unsetEnv(t, "DEEPSEEK_API_KEY", "DASHSCOPE_API_KEY")

	cfg := Load()

	if cfg.DeepSeekAPIKey != "deepseek-from-server-dir" {
		t.Fatalf("DeepSeekAPIKey = %q", cfg.DeepSeekAPIKey)
	}
	if cfg.DashScopeAPIKey != "dashscope-from-server-dir" {
		t.Fatalf("DashScopeAPIKey = %q", cfg.DashScopeAPIKey)
	}
}

func TestLoadKeepsExistingEnvironmentValues(t *testing.T) {
	repoRoot := writeBackendEnv(t, "deepseek-from-file", "dashscope-from-file")
	t.Chdir(repoRoot)
	setEnv(t, "DEEPSEEK_API_KEY", "deepseek-from-env")
	setEnv(t, "DASHSCOPE_API_KEY", "dashscope-from-env")

	cfg := Load()

	if cfg.DeepSeekAPIKey != "deepseek-from-env" {
		t.Fatalf("DeepSeekAPIKey = %q", cfg.DeepSeekAPIKey)
	}
	if cfg.DashScopeAPIKey != "dashscope-from-env" {
		t.Fatalf("DashScopeAPIKey = %q", cfg.DashScopeAPIKey)
	}
}

func writeBackendEnv(t *testing.T, deepSeekAPIKey, dashScopeAPIKey string) string {
	t.Helper()

	repoRoot := t.TempDir()
	backendDir := filepath.Join(repoRoot, "backend")
	if err := os.MkdirAll(backendDir, 0o755); err != nil {
		t.Fatalf("make backend dir: %v", err)
	}

	content := fmt.Sprintf("DEEPSEEK_API_KEY=%s\nDASHSCOPE_API_KEY=%s\n", deepSeekAPIKey, dashScopeAPIKey)
	if err := os.WriteFile(filepath.Join(backendDir, ".env"), []byte(content), 0o600); err != nil {
		t.Fatalf("write backend .env: %v", err)
	}

	return repoRoot
}

func unsetEnv(t *testing.T, keys ...string) {
	t.Helper()

	for _, key := range keys {
		oldValue, hadValue := os.LookupEnv(key)
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}
		t.Cleanup(func() {
			if hadValue {
				_ = os.Setenv(key, oldValue)
			} else {
				_ = os.Unsetenv(key)
			}
		})
	}
}

func setEnv(t *testing.T, key, value string) {
	t.Helper()

	oldValue, hadValue := os.LookupEnv(key)
	if err := os.Setenv(key, value); err != nil {
		t.Fatalf("set %s: %v", key, err)
	}
	t.Cleanup(func() {
		if hadValue {
			_ = os.Setenv(key, oldValue)
		} else {
			_ = os.Unsetenv(key)
		}
	})
}
