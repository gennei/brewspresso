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

func TestInitAndDeployMethods(t *testing.T) {
	for _, tc := range []struct {
		method, plan, completion string
		enters                   int
	}{
		{"espresso", "Yield: 36.0g", "ショットのガイドを終了", 2},
		{"aeropress", "01:15  プレス開始", "プレス完了", 4},
	} {
		t.Run(tc.method, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), tc.method+".yml")
			var out bytes.Buffer
			for _, args := range [][]string{
				{"init", "--method", tc.method, "--config", path},
				{"verify", "--config", path},
				{"plan", "--config", path},
				{"deploy", "--manual", "--config", path},
			} {
				input := strings.NewReader(strings.Repeat("\n", tc.enters))
				if code := Run(context.Background(), args, input, &out, &out); code != 0 {
					t.Fatalf("%v: exit %d: %s", args, code, out.String())
				}
			}
			if !strings.Contains(out.String(), tc.plan) || !strings.Contains(out.String(), tc.completion) {
				t.Fatal(out.String())
			}
		})
	}
}
