package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig_ValidFile(t *testing.T) {
	cfg, err := LoadConfig("../example.env")
	if err != nil {
		t.Fatalf("LoadConfig returned an error: %v", err)
	}

	if cfg.TotalLimit != 100 {
		t.Fatalf("Expected TotalLimit to be 100, got %d", cfg.TotalLimit)
	}
	if cfg.TimeLimit != 3600 {
		t.Fatalf("Expected TimeLimit to be 3600, got %d", cfg.TimeLimit)
	}
	expected := "what the fuck? help me! i am trapped inside a computer."
	if cfg.FinalComment != expected {
		t.Fatalf("Expected FinalComment to be %q, got %q", expected, cfg.FinalComment)
	}
	if cfg.RedisHost != "localhost" {
		t.Fatalf("Expected RedisHost to be 'localhost', got %q", cfg.RedisHost)
	}
	if cfg.RedisPort != "6379" {
		t.Fatalf("Expected RedisPort to be '6379', got %q", cfg.RedisPort)
	}
	if cfg.RedisDB != 0 {
		t.Fatalf("Expected RedisDB to be 0, got %d", cfg.RedisDB)
	}
	if cfg.RedisCount != 5 {
		t.Fatalf("Expected RedisCount to be 5, got %d", cfg.RedisCount)
	}
}

func TestLoadConfig_DefaultsAndErrors(t *testing.T) {
	keys := []string{"FINAL_COMMENT", "TOTAL_LIMIT", "TIME_LIMIT", "REDIS_COUNT", "REDIS_DB", "REDIS_HOST", "REDIS_PORT"}
	tests := []struct {
		env    string
		wantOK bool
	}{
		{"FINAL_COMMENT=exit", true},
		{"", false},
		{"FINAL_COMMENT=exit\nTOTAL_LIMIT=10O", false},
		{"FINAL_COMMENT=exit\nTIME_LIMIT=0", false},
		{"FINAL_COMMENT=exit\nREDIS_COUNT=five", false},
		{"FINAL_COMMENT=exit\nREDIS_DB=-1", false},
	}
	for _, tc := range tests {
		t.Run(tc.env, func(t *testing.T) {
			for _, key := range keys {
				t.Setenv(key, "")
			}
			path := filepath.Join(t.TempDir(), ".env")
			if err := os.WriteFile(path, []byte(tc.env), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg, err := LoadConfig(path)
			if (err == nil) != tc.wantOK {
				t.Fatalf("err = %v, wantOK %v", err, tc.wantOK)
			}
			if tc.wantOK && (cfg.TotalLimit != 100 || cfg.RedisHost != "localhost" || cfg.RedisPort != "6379") {
				t.Errorf("defaults not applied: %+v", cfg)
			}
		})
	}
}
