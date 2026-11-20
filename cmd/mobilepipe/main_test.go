package main

import (
	"bytes"
	"strings"
	"testing"
)

func exec(args ...string) (int, string, string) {
	var o, e bytes.Buffer
	c := run(args, &o, &e)
	return c, o.String(), e.String()
}

func TestRenderAndLintExitCodes(t *testing.T) {
	if c, o, _ := exec("jenkins", "../../examples/shop.yaml"); c != 0 || !strings.Contains(o, "pipeline {") {
		t.Fatalf("jenkins: %d", c)
	}
	if c, o, _ := exec("bamboo", "../../examples/shop.yaml"); c != 0 || !strings.HasPrefix(o, "---") {
		t.Fatalf("bamboo: %d", c)
	}
	if c, _, _ := exec("lint", "../../examples/shop.yaml"); c != 0 {
		t.Fatalf("good lint: %d", c)
	}
	if c, o, _ := exec("lint", "../../examples/broken.yaml"); c != 1 || !strings.Contains(o, "MP004") {
		t.Fatalf("broken lint: %d", c)
	}
}

func TestUsageErrors(t *testing.T) {
	if c, _, _ := exec(); c != 2 {
		t.Fatal("no args")
	}
	if c, _, e := exec("nope", "../../examples/shop.yaml"); c != 2 || !strings.Contains(e, "unknown command") {
		t.Fatal("unknown command")
	}
	if c, _, _ := exec("lint", "missing.yaml"); c != 2 {
		t.Fatal("missing file")
	}
}
