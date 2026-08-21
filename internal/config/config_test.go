package config

import (
	"os"
	"strings"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	os.Unsetenv("PORT")
	os.Unsetenv("ADDR")
	os.Unsetenv("MAX_PAGE_SIZE")
	cfg := Load()
	if cfg.Addr != ":8080" {
		t.Fatalf("default addr want :8080, got %s", cfg.Addr)
	}
	if cfg.MaxPageSize != 100 {
		t.Fatalf("default max page size want 100, got %d", cfg.MaxPageSize)
	}
}

func TestLoadPort(t *testing.T) {
	_ = os.Setenv("PORT", "9090")
	defer os.Unsetenv("PORT")
	cfg := Load()
	if cfg.Addr != ":9090" {
		t.Fatalf("addr want :9090, got %s", cfg.Addr)
	}
}

func TestLoadAddr(t *testing.T) {
	_ = os.Setenv("ADDR", "127.0.0.1:9090")
	defer os.Unsetenv("ADDR")
	cfg := Load()
	if cfg.Addr != "127.0.0.1:9090" {
		t.Fatalf("addr want 127.0.0.1:9090, got %s", cfg.Addr)
	}
}

func TestLoadMaxPageSize(t *testing.T) {
	_ = os.Setenv("MAX_PAGE_SIZE", "50")
	defer os.Unsetenv("MAX_PAGE_SIZE")
	cfg := Load()
	if cfg.MaxPageSize != 50 {
		t.Fatalf("max page size want 50, got %d", cfg.MaxPageSize)
	}
}

func TestLoadMaxPageSizeInvalid(t *testing.T) {
	_ = os.Setenv("MAX_PAGE_SIZE", "abc")
	defer os.Unsetenv("MAX_PAGE_SIZE")
	cfg := Load()
	if cfg.MaxPageSize != 100 {
		t.Fatalf("invalid max page size default want 100, got %d", cfg.MaxPageSize)
	}
}

func TestLoadMaxPageSizeNegative(t *testing.T) {
	_ = os.Setenv("MAX_PAGE_SIZE", "-1")
	defer os.Unsetenv("MAX_PAGE_SIZE")
	cfg := Load()
	if cfg.MaxPageSize != 100 {
		t.Fatalf("negative max page size default want 100, got %d", cfg.MaxPageSize)
	}
}

func TestConfigString(t *testing.T) {
	cfg := &Config{Addr: ":8080", MaxPageSize: 100}
	s := cfg.String()
	if !strings.Contains(s, "addr= :8080") && !strings.Contains(s, "addr=:8080") {
		t.Fatalf("config string should contain addr: %s", s)
	}
}

func TestGetenvDefault(t *testing.T) {
	os.Unsetenv("TEST_KEY_XYZ")
	v := getenv("TEST_KEY_XYZ", "def")
	if v != "def" {
		t.Fatalf("getenv default want def, got %s", v)
	}
}

func TestGetenvValue(t *testing.T) {
	_ = os.Setenv("TEST_KEY_XYZ", "val")
	defer os.Unsetenv("TEST_KEY_XYZ")
	v := getenv("TEST_KEY_XYZ", "def")
	if v != "val" {
		t.Fatalf("getenv value want val, got %s", v)
	}
}

func TestGetenvIntDefault(t *testing.T) {
	os.Unsetenv("TEST_INT_XYZ")
	v := getenvInt("TEST_INT_XYZ", 10)
	if v != 10 {
		t.Fatalf("getenvInt default want 10, got %d", v)
	}
}

func TestGetenvIntValue(t *testing.T) {
	_ = os.Setenv("TEST_INT_XYZ", "20")
	defer os.Unsetenv("TEST_INT_XYZ")
	v := getenvInt("TEST_INT_XYZ", 10)
	if v != 20 {
		t.Fatalf("getenvInt value want 20, got %d", v)
	}
}

func TestGetenvIntZero(t *testing.T) {
	_ = os.Setenv("TEST_INT_XYZ", "0")
	defer os.Unsetenv("TEST_INT_XYZ")
	v := getenvInt("TEST_INT_XYZ", 10)
	if v != 10 {
		t.Fatalf("getenvInt zero want default 10, got %d", v)
	}
}
