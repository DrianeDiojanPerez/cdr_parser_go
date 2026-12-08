package config

import (
	"log/slog"
	"testing"
)

func TestEveryLevelNameIsReadInAnyCase(t *testing.T) {
	for name, want := range map[string]slog.Level{
		" WARN ": slog.LevelWarn, "warning": slog.LevelWarn, "Trace": LevelTrace, "error": slog.LevelError,
	} {
		if got, err := parseLogLevel(name); err != nil || got != want {
			t.Errorf("%q gave %v, %v", name, got, err)
		}
	}

	if _, err := parseLogLevel("loud"); err == nil {
		t.Error("loud is not a level")
	}
}

func TestOnlyProductionIsProduction(t *testing.T) {
	environment, err := parseEnvironment(" Production ")

	if err != nil || !environment.IsProduction() {
		t.Fatalf("got %q, %v", environment, err)
	}

	if _, err := parseEnvironment("staging"); err == nil {
		t.Error("staging is not an environment")
	}

	if Development.IsProduction() {
		t.Error("development is not production")
	}
}

func TestEveryEncryptionNameIsReadInAnyCase(t *testing.T) {
	if got, err := parseMailEncryption(" StartTLS "); err != nil || got != MailStartTLS {
		t.Fatalf("got %q, %v", got, err)
	}

	if _, err := parseMailEncryption("ssl"); err == nil {
		t.Error("ssl is not an encryption")
	}
}

func TestAWrongSettingStopsTheLoad(t *testing.T) {
	t.Setenv("PARALLEL_FILES", "0")

	if _, err := NewAppConfig(); err == nil {
		t.Fatal("PARALLEL_FILES=0 must be refused")
	}
}
