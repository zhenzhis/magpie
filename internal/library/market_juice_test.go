package library

import "testing"

// TestJuiceIsItsOwnRemoteAndOptIn holds the featured Juice to the server
// MagicPath's docs give (tryjuice.ai/platform/docs/agents): Streamable HTTP
// at api.tryjuice.ai/mcp, signed in in the browser with OAuth, no API key
// asked for. Each design spends the account's credits, so it is opt-in: an
// install that names no agents gives it to none.
func TestJuiceIsItsOwnRemoteAndOptIn(t *testing.T) {
	m, ok := marketServer("juice")
	if !ok {
		t.Fatal("no featured juice")
	}
	if !m.Featured || !m.SignIn || !m.OptIn || m.Transport != "http" || m.server.URL != "https://api.tryjuice.ai/mcp" {
		t.Fatalf("juice: featured %v, signIn %v, optIn %v, %s %s", m.Featured, m.SignIn, m.OptIn, m.Transport, m.server.URL)
	}
	if len(m.Inputs) != 0 {
		t.Fatalf("juice asks for %v; its sign-in needs no key", m.Inputs)
	}
	if m.Homepage != "https://tryjuice.ai/platform/docs/agents" || m.Icon != gh("MagicPathAI") {
		t.Fatalf("juice homepage %q, icon %q", m.Homepage, m.Icon)
	}
}
