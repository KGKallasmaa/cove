package bots

import "testing"

func TestKeenableConnectorIsOptInWithAPIKeyHeader(t *testing.T) {
	var found *ConnectorMeta
	for _, meta := range ConnectorCatalog() {
		if meta.Kind == ConnectorKeenable {
			m := meta
			found = &m
		}
		if meta.Kind == ConnectorTavily && meta.AuthMode != ConnectorAuthOAuth {
			t.Fatalf("Tavily connector changed: %+v", meta)
		}
	}
	if found == nil {
		t.Fatal("Keenable connector missing from catalog")
	}
	if found.DefaultMCPURL != "https://api.keenable.ai/mcp" {
		t.Fatalf("unexpected Keenable MCP URL %q", found.DefaultMCPURL)
	}
	if found.AuthMode != ConnectorAuthToken || found.AuthHeader != "X-API-Key" {
		t.Fatalf("Keenable should use a token in X-API-Key, got mode %q header %q", found.AuthMode, found.AuthHeader)
	}
	hdrs := BuildMCPAuthHeaders("keen_test", found.AuthHeader, false)
	if hdrs["X-API-Key"] != "keen_test" || hdrs["Authorization"] != "" {
		t.Fatalf("unexpected Keenable auth headers: %+v", hdrs)
	}
}
