package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommands(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recipe.yml")
	call := func(args ...string) (int, string) {
		t.Helper()
		var b bytes.Buffer
		code := Run(context.Background(), args, strings.NewReader("\n\n\n\n\n\n"), &b, &b)
		return code, b.String()
	}
	for _, cmd := range []string{"init", "verify", "plan"} {
		if code, msg := call(cmd, "--config", path); code != 0 {
			t.Fatalf("%s: %d %s", cmd, code, msg)
		}
	}
	before, _ := os.ReadFile(path)
	if code, _ := call("init", "--config", path); code != 1 {
		t.Fatal("init overwrote existing file")
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(before, after) {
		t.Fatal("file changed")
	}
	if code, msg := call("deploy", "--config", path, "--manual"); code != 0 || !strings.Contains(msg, "successful") {
		t.Fatalf("%d %s", code, msg)
	}
	for _, args := range [][]string{{"unknown"}, {"plan", "extra"}, {"plan", "--manual"}} {
		if code, _ := call(args...); code != 2 {
			t.Fatal("expected usage error")
		}
	}
	if code, _ := call("verify", "--config", path+"missing"); code != 1 {
		t.Fatal("missing config accepted")
	}
	if code, _ := call("--help"); code != 0 {
		t.Fatal("help failed")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if code := Run(ctx, []string{"deploy", "--config", path}, nil, &bytes.Buffer{}, &bytes.Buffer{}); code != 130 {
		t.Fatalf("cancel exit = %d", code)
	}
}
