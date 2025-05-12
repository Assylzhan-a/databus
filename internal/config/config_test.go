package config

import (
	"os"
	"testing"
	"time"
)

func TestNewConfigDefaults(t *testing.T) {
	cfg := NewConfig()

	// defaults
	if cfg.Server.Port != 8080 {
		t.Errorf("Expected default port 8080, got %d", cfg.Server.Port)
	}
	if cfg.Server.ReadTimeout != 10*time.Second {
		t.Errorf("Expected default read timeout 10s, got %v", cfg.Server.ReadTimeout)
	}
	if cfg.Server.WriteTimeout != 10*time.Second {
		t.Errorf("Expected default write timeout 10s, got %v", cfg.Server.WriteTimeout)
	}
	if cfg.Server.IdleTimeout != 120*time.Second {
		t.Errorf("Expected default idle timeout 120s, got %v", cfg.Server.IdleTimeout)
	}

	if cfg.Store.ChannelBufferSize != 100 {
		t.Errorf("Expected default channel buffer size 100, got %d", cfg.Store.ChannelBufferSize)
	}

	if cfg.Processor.NumWorkers != 3 {
		t.Errorf("Expected default num workers 3, got %d", cfg.Processor.NumWorkers)
	}
}

func TestNewConfigFromEnv(t *testing.T) {
	os.Setenv("SERVER_PORT", "9090")
	os.Setenv("SERVER_READ_TIMEOUT", "20s")
	os.Setenv("STORE_CHANNEL_BUFFER_SIZE", "200")
	os.Setenv("PROCESSOR_NUM_WORKERS", "5")

	defer func() {
		os.Unsetenv("SERVER_PORT")
		os.Unsetenv("SERVER_READ_TIMEOUT")
		os.Unsetenv("STORE_CHANNEL_BUFFER_SIZE")
		os.Unsetenv("PROCESSOR_NUM_WORKERS")
	}()

	cfg := NewConfig()

	if cfg.Server.Port != 9090 {
		t.Errorf("Expected port 9090 from env, got %d", cfg.Server.Port)
	}
	if cfg.Server.ReadTimeout != 20*time.Second {
		t.Errorf("Expected read timeout 20s from env, got %v", cfg.Server.ReadTimeout)
	}
	if cfg.Store.ChannelBufferSize != 200 {
		t.Errorf("Expected channel buffer size 200 from env, got %d", cfg.Store.ChannelBufferSize)
	}
	if cfg.Processor.NumWorkers != 5 {
		t.Errorf("Expected num workers 5 from env, got %d", cfg.Processor.NumWorkers)
	}
}

func TestInvalidEnvValues(t *testing.T) {
	os.Setenv("SERVER_PORT", "invalid")
	os.Setenv("SERVER_READ_TIMEOUT", "invalid")

	defer func() {
		os.Unsetenv("SERVER_PORT")
		os.Unsetenv("SERVER_READ_TIMEOUT")
	}()

	cfg := NewConfig()

	if cfg.Server.Port != 8080 {
		t.Errorf("Expected default port 8080 for invalid value, got %d", cfg.Server.Port)
	}
	if cfg.Server.ReadTimeout != 10*time.Second {
		t.Errorf("Expected default read timeout 10s for invalid value, got %v", cfg.Server.ReadTimeout)
	}
}
