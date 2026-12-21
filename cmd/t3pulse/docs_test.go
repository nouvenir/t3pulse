package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestCommandReference(t *testing.T) {
	data, err := os.ReadFile("../../docs/cli.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(data)
	for _, match := range regexp.MustCompile(`(?m)^  t3pulse ([a-z]+)`).FindAllStringSubmatch(usage, -1) {
		if !strings.Contains(doc, "\n## "+match[1]+"\n") {
			t.Errorf("missing command section for %s", match[1])
		}
	}
	for _, flag := range regexp.MustCompile(`--[a-z-]+`).FindAllString(usage+initUsage, -1) {
		if !strings.Contains(doc, flag) {
			t.Errorf("missing flag %s", flag)
		}
	}
}
