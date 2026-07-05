package config

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("APP_ENV", "")
	t.Setenv("READ_TIMEOUT", "")
	t.Setenv("WRITE_TIMEOUT", "")
	t.Setenv("MAX_REQUEST_BODY_BYTES", "")

	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, "8080", cfg.Port)
	require.Equal(t, slog.LevelInfo, cfg.LogLevel)
	require.Equal(t, "local", cfg.AppEnv)
	require.Equal(t, 10*time.Second, cfg.ReadTimeout)
	require.Equal(t, 35*time.Second, cfg.WriteTimeout)
	require.Equal(t, int64(1048576), cfg.MaxRequestBodyBytes)
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("LOG_LEVEL", "warn")
	t.Setenv("APP_ENV", "test")
	t.Setenv("READ_TIMEOUT", "2s")
	t.Setenv("WRITE_TIMEOUT", "3s")
	t.Setenv("MAX_REQUEST_BODY_BYTES", "2048")

	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, "9090", cfg.Port)
	require.Equal(t, slog.LevelWarn, cfg.LogLevel)
	require.Equal(t, "test", cfg.AppEnv)
	require.Equal(t, 2*time.Second, cfg.ReadTimeout)
	require.Equal(t, 3*time.Second, cfg.WriteTimeout)
	require.Equal(t, int64(2048), cfg.MaxRequestBodyBytes)
}

func TestLoadInvalidValues(t *testing.T) {
	t.Run("log level", func(t *testing.T) {
		t.Setenv("LOG_LEVEL", "verbose")
		_, err := Load()
		require.Error(t, err)
	})
	t.Run("duration", func(t *testing.T) {
		t.Setenv("LOG_LEVEL", "info")
		t.Setenv("READ_TIMEOUT", "bad")
		_, err := Load()
		require.Error(t, err)
	})
	t.Run("nonpositive duration", func(t *testing.T) {
		t.Setenv("READ_TIMEOUT", "0s")
		_, err := Load()
		require.Error(t, err)
	})
	t.Run("body not int", func(t *testing.T) {
		t.Setenv("READ_TIMEOUT", "")
		t.Setenv("MAX_REQUEST_BODY_BYTES", "many")
		_, err := Load()
		require.Error(t, err)
	})
	t.Run("body nonpositive", func(t *testing.T) {
		t.Setenv("MAX_REQUEST_BODY_BYTES", "0")
		_, err := Load()
		require.Error(t, err)
	})
}

func TestParseLogLevelAliases(t *testing.T) {
	level, err := parseLogLevel("warning")
	require.NoError(t, err)
	require.Equal(t, slog.LevelWarn, level)

	level, err = parseLogLevel("error")
	require.NoError(t, err)
	require.Equal(t, slog.LevelError, level)

	level, err = parseLogLevel("debug")
	require.NoError(t, err)
	require.Equal(t, slog.LevelDebug, level)
}
