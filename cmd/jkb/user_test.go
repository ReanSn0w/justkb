package main

import (
	"strings"
	"testing"

	"github.com/jessevdk/go-flags"
)

func TestUserAddOptions(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want userAdd
	}{
		{[]string{"ada"}, userAdd{Args: userArgs{"ada"}, Role: "member"}},
		{[]string{"--display-name", "Ada Lovelace", "--email", "ada@example.test", "--role", "admin", "ada"},
			userAdd{Args: userArgs{"ada"}, Role: "admin", DisplayName: "Ada Lovelace", Email: "ada@example.test"}},
	} {
		p := newParser()
		var got *userAdd
		p.CommandHandler = func(cmd flags.Commander, args []string) error {
			got = cmd.(*userAdd)
			return nil
		}
		if _, err := p.ParseArgs(append([]string{"user", "add"}, tc.args...)); err != nil {
			t.Fatal(err)
		}
		if got == nil || *got != tc.want {
			t.Fatalf("got %+v, want %+v", got, tc.want)
		}
	}
}

func TestUserValidationBeforeConfig(t *testing.T) {
	t.Setenv("JKB_COOKIE_SECURE", "invalid")
	for _, command := range []string{"add", "password", "show", "enable", "disable"} {
		for _, args := range [][]string{nil, {" "}, {"ada", "other"}, {"ada"}} {
			_, err := newParser().ParseArgs(append([]string{"user", command}, args...))
			valid := len(args) == 1 && args[0] == "ada"
			if err == nil || strings.Contains(err.Error(), "JKB_COOKIE_SECURE") != valid {
				t.Fatalf("user %s %q: %v", command, args, err)
			}
		}
	}
	if _, err := newParser().ParseArgs([]string{"user", "add", "--role", "owner", "ada"}); err == nil || strings.Contains(err.Error(), "JKB_COOKIE_SECURE") {
		t.Fatalf("invalid role: %v", err)
	}
}
