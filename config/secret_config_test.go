package config

import (
	"fmt"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestSecretString(t *testing.T) {
	if got := fmt.Sprintf("%v", Secret("")); got != "" {
		t.Errorf("expected empty string for empty secret, got %q", got)
	}
	if got := fmt.Sprintf("%v", Secret("postgres://user:hunter2@localhost/db")); got != "<secret>" {
		t.Errorf("expected <secret>, got %q", got)
	}
}

func TestStaticConfigErrorRedactsDSN(t *testing.T) {
	const password = "hunter2"
	dsn := "postgres://user:" + password + "@localhost:5432/db"

	input := fmt.Sprintf("targets:\n  a: %q\n  b: %q\n", dsn, dsn)

	var sc StaticConfig
	err := yaml.Unmarshal([]byte(input), &sc)
	if err == nil {
		t.Fatal("expected duplicate data source name error, got nil")
	}
	if strings.Contains(err.Error(), password) {
		t.Fatalf("error message leaks the DSN password: %v", err)
	}
}
