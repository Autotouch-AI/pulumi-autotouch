package provider

import (
	"encoding/json"
	"testing"

	"github.com/blang/semver"
	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/integration"
)

func TestProviderSchema(t *testing.T) {
	srv := integration.NewServer(Name, semver.MustParse(Version), Provider())
	resp, err := srv.GetSchema(p.GetSchemaRequest{Version: 0})
	if err != nil {
		t.Fatalf("GetSchema failed: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(resp.Schema), &parsed); err != nil {
		t.Fatalf("schema is not valid JSON: %v", err)
	}
	if parsed["name"] != "autotouch" {
		t.Fatalf("expected name=autotouch, got %v", parsed["name"])
	}
	if parsed["publisher"] != "Autotouch AI" {
		t.Fatalf("expected publisher='Autotouch AI', got %v", parsed["publisher"])
	}
}
