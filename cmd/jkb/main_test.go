package main

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestCLI(t *testing.T) {
	if os.Getenv("JKB_TEST_CLI") == "1" {
		os.Args = os.Args[2:]
		main()
		return
	}
	t.Setenv("JKB_TEST_CLI", "1")
	t.Setenv("JKB_COOKIE_SECURE", "invalid") // Help and usage errors must not start the server or open the database.
	for _, tc := range []struct {
		args string
		want string
		ok   bool
	}{
		{"--help", "jkb migrate", true},
		{"admin user show --help", "jkb admin user show", true},
		{"migrate --help", "jkb migrate", true},
		{"migrate typo", "unknown migration command", false},
		{"typo", "unknown command", false},
		{"", "invalid configuration", false},
	} {
		t.Run(tc.args, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			args := append([]string{"-test.run=^TestCLI$", "--"}, strings.Fields(tc.args)...)
			out, err := exec.CommandContext(ctx, os.Args[0], args...).CombinedOutput()
			if (err == nil) != tc.ok || !strings.Contains(string(out), tc.want) {
				t.Fatalf("jkb %s: %v, output: %s", tc.args, err, out)
			}
		})
	}
}
