package platform

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPathDirsIgnoresAmbientPATH(t *testing.T) {
	home := t.TempDir()
	extra := filepath.Join(t.TempDir(), "project-tools")
	if err := os.MkdirAll(extra, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", extra+string(os.PathListSeparator)+"/usr/bin:/bin")
	got := (LocalPaths{}).PathDirs(home)
	for _, dir := range got {
		if filepath.Clean(dir) == filepath.Clean(extra) {
			t.Fatalf("ambient PATH leaked into CLI inventory: %s", extra)
		}
	}
}

func TestPathDirsIncludesNVMNodeBins(t *testing.T) {
	home := t.TempDir()
	bin := filepath.Join(home, ".nvm", "versions", "node", "v22.0.0", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	got := (LocalPaths{}).PathDirs(home)
	for _, dir := range got {
		if filepath.Clean(dir) == filepath.Clean(bin) {
			return
		}
	}
	t.Fatalf("nvm bin not discovered: %v", got)
}

func TestNodeVersionOrdering(t *testing.T) {
	if nodeVersionAt("/home/u/.nvm/versions/node/v22.1.0/bin") <= nodeVersionAt("/home/u/.nvm/versions/node/v22.0.1/bin") {
		t.Fatal("major/minor/patch ordering is wrong")
	}
}

func TestDefaultRootsIncludesMiniMaxCode(t *testing.T) {
	home := t.TempDir()
	var found *RootSpec
	for _, root := range (LocalPaths{}).DefaultRoots(home) {
		if root.ID == "minimax" {
			matched := root
			found = &matched
			break
		}
	}
	if found == nil {
		t.Fatal("minimax root missing from DefaultRoots")
	}
	if want := filepath.Join(home, ".minimax", "skills"); filepath.Clean(found.Path) != filepath.Clean(want) {
		t.Fatalf("path = %q, want %q", found.Path, want)
	}
	if found.Label != "MiniMax Code" || found.LogicalAgent != "MiniMax Code" {
		t.Fatalf("labels = %q / %q", found.Label, found.LogicalAgent)
	}
	if found.Kind != RootKnownAgent || !found.Known {
		t.Fatalf("kind = %q known = %v", found.Kind, found.Known)
	}
	if found.SharedSkills {
		t.Fatal("minimax root must not be marked as shared skills")
	}
}

func TestExecutableEnvPrependsExecutableDir(t *testing.T) {
	env := ExecutableEnv([]string{"HOME=/tmp", "PATH=/usr/bin"}, "/opt/node/bin/node")
	var path string
	for _, entry := range env {
		if len(entry) >= 5 && entry[:5] == "PATH=" {
			path = entry[5:]
		}
	}
	if !strings.Contains(path, "/opt/node/bin") || !strings.Contains(path, "/usr/bin") {
		t.Fatalf("PATH = %q", path)
	}
}
