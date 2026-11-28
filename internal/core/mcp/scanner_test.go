package mcp

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestScanJSONAndTOML(t *testing.T) {
	dir := t.TempDir()
	jsonPath := writeConfig(t, dir, "mcp.json", `{"mcpServers":{"demo":{"command":"npx","args":["-y","demo-mcp"],"env":{"TOKEN":"secret-value"}},"off":{"command":"npx","args":["off"],"enabled":false}}}`)
	tomlPath := writeConfig(t, dir, "config.toml", "[mcp_servers.codex]\ncommand = \"/does/not/exist\"\nargs = [\"--stdio\"]\n[mcp_servers.codex.env]\nCODEX_KEY = \"hidden-value\"\n")
	servers := scanConfigs(context.Background(), []configSpec{
		{label: "A", path: jsonPath, format: "json"},
		{label: "B", path: tomlPath, format: "codex"},
	})
	if len(servers) != 3 {
		t.Fatalf("servers = %#v", servers)
	}
	byName := map[string]int{}
	for i, server := range servers {
		byName[server.Name] = i
		if strings.Contains(strings.Join(server.EnvKeys, ","), "secret") {
			t.Fatalf("env values must not be returned: %#v", server)
		}
	}
	codex := servers[byName["codex"]]
	if codex.Status != "missing" || len(codex.EnvKeys) != 1 || codex.EnvKeys[0] != "CODEX_KEY" {
		t.Fatalf("codex = %#v", codex)
	}
	demo := servers[byName["demo"]]
	if demo.Status != "ok" || len(demo.EnvKeys) != 1 || demo.EnvKeys[0] != "TOKEN" {
		t.Fatalf("demo = %#v", demo)
	}
	if servers[byName["off"]].Status != "disabled" {
		t.Fatalf("off = %#v", servers[byName["off"]])
	}
}

func TestScanDeduplicatesAcrossAgents(t *testing.T) {
	dir := t.TempDir()
	a := writeConfig(t, dir, "a.json", `{"mcpServers":{"shared":{"command":"npx","args":["-y","shared"],"env":{"A":"1"}}}}`)
	b := writeConfig(t, dir, "b.json", `{"mcpServers":{"shared":{"command":"npx","args":["-y","shared"],"env":{"B":"2"}}}}`)
	servers := scanConfigs(context.Background(), []configSpec{
		{label: "A", path: a, format: "json"},
		{label: "B", path: b, format: "json"},
	})
	if len(servers) != 1 || len(servers[0].Agents) != 2 {
		t.Fatalf("servers = %#v", servers)
	}
	if strings.Join(servers[0].EnvKeys, ",") != "A,B" {
		t.Fatalf("env keys = %#v", servers[0].EnvKeys)
	}
}

func TestConfigsIncludesMiniMaxCode(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	var spec *configSpec
	for _, candidate := range configs() {
		if candidate.label == "MiniMax Code" {
			matched := candidate
			spec = &matched
			break
		}
	}
	if spec == nil {
		t.Fatal("MiniMax Code MCP config is not registered")
	}
	want := filepath.Join(home, ".minimax", "mcp", "mcp.json")
	if filepath.Clean(spec.path) != filepath.Clean(want) {
		t.Fatalf("path = %q, want %q", spec.path, want)
	}
	if spec.format != "json" {
		t.Fatalf("format = %q", spec.format)
	}
	if err := os.MkdirAll(filepath.Dir(spec.path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(spec.path, []byte(`{"mcpServers":{"demo":{"command":"npx","args":["-y","demo-mcp"]}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	servers := scanConfigs(context.Background(), []configSpec{*spec})
	if len(servers) != 1 {
		t.Fatalf("servers = %#v", servers)
	}
	if servers[0].Name != "demo" {
		t.Fatalf("name = %q", servers[0].Name)
	}
	if len(servers[0].Agents) != 1 || servers[0].Agents[0].Label != "MiniMax Code" {
		t.Fatalf("agents = %#v", servers[0].Agents)
	}
}

func TestProjectConfigsAreScoped(t *testing.T) {
	project := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, ".mcp.json"), []byte(`{"mcpServers":{"project-only":{"command":"npx","args":["-y","demo"]}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	servers := scanConfigs(context.Background(), projectConfigs(project))
	if len(servers) != 1 {
		t.Fatalf("servers = %d", len(servers))
	}
	if servers[0].Name != "project-only" || servers[0].Agents[0].Scope != project {
		t.Fatalf("server = %+v", servers[0])
	}
}

func TestCommandExistsUsesResolvedPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "fake-mcp")
	if err := os.WriteFile(path, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !commandExists(path) {
		t.Fatal("expected absolute command to exist")
	}
	if commandExists(filepath.Join(dir, "missing-mcp")) {
		t.Fatal("missing command reported as present")
	}
}

func TestFindCommandInDirFindsExtensions(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("PATHEXT is Windows-only")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "npx.cmd")
	if err := os.WriteFile(path, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := findCommandInDir(dir, "npx"); got != path {
		t.Fatalf("got %q", got)
	}
}
