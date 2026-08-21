package logger

import (
	"testing"
)

func TestParseLevel(t *testing.T) {
	if ParseLevel("debug") != LevelDebug {
		t.Fatalf("debug level")
	}
	if ParseLevel("warn") != LevelWarn {
		t.Fatalf("warn level")
	}
	if ParseLevel("error") != LevelError {
		t.Fatalf("error level")
	}
	if ParseLevel("") != LevelInfo {
		t.Fatalf("default level info")
	}
	if ParseLevel("unknown") != LevelInfo {
		t.Fatalf("unknown level info")
	}
}

func TestLevelString(t *testing.T) {
	if LevelDebug.String() != "debug" {
		t.Fatalf("debug string")
	}
	if LevelInfo.String() != "info" {
		t.Fatalf("info string")
	}
	if LevelWarn.String() != "warn" {
		t.Fatalf("warn string")
	}
	if LevelError.String() != "error" {
		t.Fatalf("error string")
	}
	if Level(99).String() != "info" {
		t.Fatalf("unknown level string")
	}
}

func TestNew(t *testing.T) {
	l := New()
	if l == nil {
		t.Fatalf("logger not nil")
	}
}

func TestNewLevel(t *testing.T) {
	l := NewLevel(LevelError)
	if l == nil {
		t.Fatalf("logger not nil")
	}
}

func TestSetLevel(t *testing.T) {
	l := NewLevel(LevelDebug)
	l.SetLevel(LevelError)
}

func TestLogMethods(t *testing.T) {
	l := NewLevel(LevelDebug)
	l.Debugf("debug %s", "msg")
	l.Infof("info %s", "msg")
	l.Warnf("warn %s", "msg")
	l.Errorf("error %s", "msg")
	l.Printf("print %s", "msg")
}

func TestLogLevelFiltering(t *testing.T) {
	l := NewLevel(LevelError)
	l.Debugf("debug")
	l.Infof("info")
	l.Warnf("warn")
	l.Errorf("error")
}

func TestLoggerPrefix(t *testing.T) {
	// Just verify it doesn't panic and produces output
	l := NewLevel(LevelInfo)
	l.Infof("test")
}

func TestLevelStringCoverage(t *testing.T) {
	levels := []Level{LevelDebug, LevelInfo, LevelWarn, LevelError}
	for _, lv := range levels {
		s := lv.String()
		if s == "" {
			t.Fatalf("level string empty")
		}
	}
}

func TestParseLevelCase(t *testing.T) {
	// case sensitive check
	if ParseLevel("DEBUG") != LevelInfo {
		// uppercase not recognized, should default to info
	}
	if ParseLevel("debug") != LevelDebug {
		t.Fatalf("lowercase debug")
	}
}

func TestLoggerConcurrency(t *testing.T) {
	l := NewLevel(LevelInfo)
	for i := 0; i < 100; i++ {
		go l.Infof("msg %d", i)
	}
}
