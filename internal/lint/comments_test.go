package lint

import (
	"bytes"
	"fmt"
	"go/scanner"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"go.yaml.in/yaml/v3"
)

type comment struct {
	path, text string
}

func TestNoComments(t *testing.T) {
	baseline := map[comment]int{}
	for _, problem := range lintComments(os.DirFS("../.."), baseline) {
		t.Error(problem)
	}
}

func lintComments(root fs.FS, baseline map[comment]int) []string {
	var problems []string
	err := fs.WalkDir(root, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path == ".git" || path == "dist" || entry.Name() == "vendor" {
				return fs.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() || path == "config.yml" || path == "deploy/ntfy/server.yml" {
			return nil
		}
		scan := scanners[filepath.Ext(strings.TrimSuffix(path, ".in"))]
		if scan == nil {
			return nil
		}
		src, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}
		err = scan(src, func(line int, text string) {
			key := comment{path, text}
			if baseline[key] == 0 {
				problems = append(problems, fmt.Sprintf("%s:%d: remove the comment or record the decision in docs/adr", path, line))
				return
			}
			baseline[key]--
		})
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		return nil
	})
	if err != nil {
		problems = append(problems, err.Error())
	}
	for key, left := range baseline {
		if left != 0 {
			problems = append(problems, fmt.Sprintf("%s: remove %d obsolete comment allowances", key.path, left))
		}
	}
	return problems
}

type scanFunc func([]byte, func(int, string)) error

var scanners = map[string]scanFunc{
	".go": scanGo, ".mod": scanGo,
	".yml": scanYAML, ".yaml": scanYAML,
	".service": templateComments(`(?m)^[ \t]*([#;].*)`),
	".plist":   templateComments(`(?s)(<!--.*?-->)`),
	".svg":     templateComments(`(?s)(<!--.*?-->|/\*.*?\*/)`),
	".rb":      templateComments(`(?m)"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|(#.*|^=begin\b.*)`),
}

func templateComments(pattern string) scanFunc {
	re := regexp.MustCompile(pattern)
	return func(src []byte, report func(int, string)) error {
		for _, match := range re.FindAllSubmatchIndex(src, -1) {
			if start, end := match[2], match[3]; start >= 0 {
				report(1+bytes.Count(src[:start], []byte("\n")), string(src[start:end]))
			}
		}
		return nil
	}
}

func scanGo(src []byte, report func(int, string)) error {
	file := token.NewFileSet().AddFile("", -1, len(src))
	var s scanner.Scanner
	s.Init(file, src, nil, scanner.ScanComments)
	for {
		pos, tok, text := s.Scan()
		switch tok {
		case token.EOF:
			return nil
		case token.COMMENT:
			report(file.PositionFor(pos, false).Line, text)
		}
	}
}

func scanYAML(src []byte, report func(int, string)) error {
	dec := yaml.NewDecoder(bytes.NewReader(src))
	for first := true; ; first = false {
		var doc yaml.Node
		if err := dec.Decode(&doc); err == io.EOF {
			if first && len(bytes.TrimSpace(src)) > 0 {
				report(1, string(bytes.TrimSpace(src)))
			}
			return nil
		} else if err != nil {
			return err
		}
		yamlComments(&doc, report)
	}
}

func yamlComments(n *yaml.Node, report func(int, string)) {
	if n.HeadComment != "" {
		report(max(1, n.Line-strings.Count(n.HeadComment, "\n")-1), n.HeadComment)
	}
	if n.LineComment != "" {
		report(n.Line, n.LineComment)
	}
	if n.FootComment != "" {
		report(n.Line+1, n.FootComment)
	}
	for _, child := range n.Content {
		yamlComments(child, report)
	}
}

func TestCommentRatchet(t *testing.T) {
	for _, tc := range []struct {
		path, src string
		want      int
	}{
		{"main.go", "var url = \"https://host\" // old\nvar text = `/* literal */`", 0},
		{"main.go", "// old\n// old", 1},
		{"main.go", "// replacement", 2},
		{"main.go", "", 1},
		{"new.go", "// old\n/* block\ncomment */", 2},
		{"config.yaml", "value: '# quoted'\nbody: |\n  # literal\n---\nvalue: 1 # inline", 1},
		{"test.yml", "# only", 1},
		{"test.service", "; note", 1},
		{"test.plist", "<!-- note -->", 1},
		{"logo.svg", "<style>/* note */</style>", 1},
		{"formula.rb.in", "run \"#{bin}/t3pulse\" # note", 1},
	} {
		tree := fstest.MapFS{tc.path: {Data: []byte(tc.src)}}
		baseline := map[comment]int{}
		if tc.path == "main.go" {
			baseline[comment{"main.go", "// old"}] = 1
		}
		if got := lintComments(tree, baseline); len(got) != tc.want {
			t.Errorf("%s %q: want %d problems, got %v", tc.path, tc.src, tc.want, got)
		}
	}
}
