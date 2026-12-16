package testenv

import (
	"bufio"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

var loadOnce sync.Once

func integrationEnabled() bool {
	return os.Getenv("VB_RUN_INTEGRATION") == "1"
}

// RequireIntegration 在未显式启用集成测试时跳过当前用例；
// 启用后按需从仓库根目录加载一次 .env（不覆盖已有环境变量）。
func RequireIntegration(t *testing.T) {
	t.Helper()
	if !integrationEnabled() {
		t.Skip("集成测试未启用；设置 VB_RUN_INTEGRATION=1 后运行")
	}
	loadOnce.Do(func() {
		if path := findDotEnv(); path != "" {
			_ = loadDotEnv(path)
		}
	})
}

func DiscardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func EnvDefault(key, fallback string) (string, bool) {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value, false
	}
	return fallback, true
}

func EnvIntDefault(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return n
}

func findDotEnv() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for {
		candidate := filepath.Join(dir, ".env")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func loadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" {
			continue
		}
		if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') ||
			(value[0] == '\'' && value[len(value)-1] == '\'')) {
			value = value[1 : len(value)-1]
		}
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			return err
		}
	}
	return scanner.Err()
}
