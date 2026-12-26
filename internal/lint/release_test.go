package lint

import (
	"os"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"
)

func readYAML(t *testing.T, name string, dst any) {
	t.Helper()
	b, err := os.ReadFile("../../" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := yaml.Unmarshal(b, dst); err != nil {
		t.Fatal(err)
	}
}

func TestReleaseFiles(t *testing.T) {
	var cfg struct {
		Release  struct{ Disable bool }
		Archives []struct{ Files []string }
	}
	readYAML(t, ".goreleaser.yaml", &cfg)
	if !cfg.Release.Disable || len(cfg.Archives) == 0 {
		t.Fatal("GoReleaser should build archives and leave publication to GitHub Actions")
	}
	link := regexp.MustCompile(`\]\(([^)#]+)`)
	private := regexp.MustCompile(`/(Users|home)/[a-zA-Z0-9_.-]+|-----BEGIN [A-Z ]*PRIVATE KEY-----`)
	root, err := os.OpenRoot("../..")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	local := regexp.MustCompile(`(^|/)(\.env|config\.yml|server\.yml|session\.json|state\.json|.*\.(token|bak))$`)
	for _, archive := range cfg.Archives {
		for _, name := range []string{
			"README.md", "LICENSE", "deploy/licenses/Go.txt", "deploy/licenses/Apache-2.0.txt",
			"deploy/licenses/go-yaml.txt", "deploy/licenses/go-yaml-NOTICE.txt",
		} {
			if !slices.Contains(archive.Files, name) {
				t.Errorf("missing %s", name)
			}
		}
		for _, name := range archive.Files {
			if path.Clean(name) != name || strings.HasPrefix(name, "docs/designs/") || local.MatchString(name) {
				t.Errorf("unexpected release path %q", name)
				continue
			}
			data, err := root.ReadFile(name)
			if err != nil {
				t.Error(err)
				continue
			}
			for _, match := range private.FindAllString(string(data), -1) {
				if match != "/Users/example" && match != "/home/example" {
					t.Errorf("%s contains a private path or key", name)
				}
			}
			if path.Ext(name) != ".md" {
				continue
			}
			for _, match := range link.FindAllStringSubmatch(string(data), -1) {
				target := match[1]
				if !strings.Contains(target, ":") && !slices.Contains(archive.Files, path.Join(path.Dir(name), target)) {
					t.Errorf("%s links to %q outside the archive", name, target)
				}
			}
		}
	}
}

func TestHomebrewFormula(t *testing.T) {
	file := path.Join(t.TempDir(), "checksums.txt")
	render := func(tag, sums string) ([]byte, error) {
		if err := os.WriteFile(file, []byte(sums), 0600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("bash", "deploy/homebrew/formula.sh", tag, file)
		cmd.Dir = "../.."
		return cmd.CombinedOutput()
	}
	targets := []string{"darwin_arm64", "darwin_amd64", "linux_arm64", "linux_amd64"}
	var sums string
	for i, target := range targets {
		sums += strings.Repeat(string("abcd"[i]), 64) + "  t3pulse_" + target + ".tar.gz\n"
	}
	out, err := render("v1.2.3", sums)
	if err != nil || !strings.Contains(string(out), `version "1.2.3"`) {
		t.Fatalf("render: %v, %s", err, out)
	}
	for i, target := range targets {
		if !regexp.MustCompile(target + `[.]tar[.]gz"\s+sha256 "` + strings.Repeat(string("abcd"[i]), 64) + `"`).Match(out) {
			t.Errorf("incorrect checksum for %s", target)
		}
	}
	for _, invalid := range []string{"", sums + sums} {
		if _, err := render("v1.2.3", invalid); err == nil {
			t.Error("accepted missing or duplicate checksums")
		}
	}
	if _, err := render("v1.2.3-rc.1", sums); err == nil {
		t.Error("accepted a prerelease")
	}
}

func TestNtfyExamples(t *testing.T) {
	var server struct {
		Listen string        `yaml:"listen-http"`
		Access string        `yaml:"auth-default-access"`
		Cache  time.Duration `yaml:"cache-duration"`
	}
	var compose struct {
		Services map[string]struct{ Ports []string }
	}
	readYAML(t, "deploy/ntfy/server.example.yml", &server)
	readYAML(t, "deploy/ntfy/compose.yml", &compose)
	if server.Listen != "127.0.0.1:8080" || !slices.Equal(compose.Services["ntfy"].Ports, []string{"127.0.0.1:8080:8080"}) {
		t.Error("ntfy must only listen on host loopback")
	}
	if server.Access != "deny-all" || server.Cache <= 24*time.Hour {
		t.Error("expected private topics cached beyond the directory refresh interval")
	}
}
