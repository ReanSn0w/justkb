package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/ReanSn0w/justkb/internal/board"
	"github.com/ReanSn0w/justkb/internal/config"
	"github.com/ReanSn0w/justkb/internal/database"
	"golang.org/x/term"
)

type userCommands struct {
	Add      userAdd      `command:"add" description:"Create an active user"`
	Password userPassword `command:"password" description:"Reset a user's password and revoke their web sessions"`
	Show     userShow     `command:"show" description:"Show non-sensitive user information"`
	Enable   userEnable   `command:"enable" description:"Enable a user"`
	Disable  userDisable  `command:"disable" description:"Disable a user and revoke their web sessions"`
}

type userArgs struct {
	Username string `positional-arg-name:"username"`
}

type userAdd struct {
	DisplayName string   `long:"display-name" description:"Name shown in the interface (defaults to username)"`
	Email       string   `long:"email" description:"Optional email address"`
	Role        string   `long:"role" choice:"admin" choice:"member" default:"member" description:"User role"`
	Args        userArgs `positional-args:"yes" required:"yes"`
}

type userShow struct {
	Args userArgs `positional-args:"yes" required:"yes"`
}

type userPassword userShow
type userEnable userShow
type userDisable userShow

func (a userArgs) run(action func(context.Context, *board.Service, string) error) error {
	username := strings.TrimSpace(a.Username)
	if username == "" {
		return errors.New("username must not be blank")
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	db, err := database.Open(ctx, cfg.DatabasePath)
	if err != nil {
		return err
	}
	defer db.Close()
	return action(ctx, board.NewService(db), username)
}

func (c userAdd) Execute([]string) error {
	return c.Args.run(func(ctx context.Context, service *board.Service, username string) error {
		password, err := readPassword(os.Stdin, os.Stderr)
		if err != nil {
			return err
		}
		defer clear(password)
		name := strings.TrimSpace(c.DisplayName)
		if name == "" {
			name = username
		}
		user, err := service.CreateUser(ctx, username, name, strings.TrimSpace(c.Email), c.Role, string(password))
		if err != nil {
			return fmt.Errorf("create user: %w", err)
		}
		fmt.Fprintf(os.Stdout, "created %s user %s (%s)\n", user.Role, user.Username, user.ID)
		return nil
	})
}

func (c userPassword) Execute([]string) error {
	return c.Args.run(func(ctx context.Context, service *board.Service, username string) error {
		password, err := readPassword(os.Stdin, os.Stderr)
		if err != nil {
			return err
		}
		defer clear(password)
		if err := service.ResetUserPasswordByUsername(ctx, username, string(password)); err != nil {
			return fmt.Errorf("reset user password: %w", err)
		}
		fmt.Fprintf(os.Stdout, "reset password for user %s and revoked web sessions\n", username)
		return nil
	})
}

func (c userShow) Execute([]string) error {
	return c.Args.run(func(ctx context.Context, service *board.Service, username string) error {
		user, err := service.UserByUsername(ctx, username)
		if err != nil {
			return fmt.Errorf("get user: %w", err)
		}
		groups, err := service.ListGroups(ctx)
		if err != nil {
			return fmt.Errorf("list user groups: %w", err)
		}
		printUser(os.Stdout, user, groups)
		return nil
	})
}

func (c userEnable) Execute([]string) error  { return c.Args.setActive(true) }
func (c userDisable) Execute([]string) error { return c.Args.setActive(false) }

func (a userArgs) setActive(active bool) error {
	return a.run(func(ctx context.Context, service *board.Service, username string) error {
		user, err := service.SetUserActiveByUsername(ctx, username, active)
		if err != nil {
			return fmt.Errorf("set user active=%t: %w", active, err)
		}
		fmt.Fprintf(os.Stdout, "user %s active=%t\n", user.Username, user.IsActive)
		return nil
	})
}

func printUser(output io.Writer, user board.User, groups []board.Group) {
	email := "-"
	if user.Email != nil {
		email = *user.Email
	}
	fmt.Fprintf(output, "ID: %s\nUsername: %s\nDisplay name: %s\nEmail: %s\nRole: %s\nActive: %t\nGroups:\n",
		user.ID, user.Username, user.DisplayName, email, user.Role, user.IsActive)
	membership := make(map[string]bool, len(user.GroupIDs))
	for _, id := range user.GroupIDs {
		membership[id] = true
	}
	count := 0
	for _, group := range groups {
		if membership[group.ID] {
			fmt.Fprintf(output, "  - %s (%s)\n", group.Name, group.ID)
			count++
		}
	}
	if count == 0 {
		fmt.Fprintln(output, "  -")
	}
}

func readPassword(input *os.File, output io.Writer) ([]byte, error) {
	inputFD := int(input.Fd())
	if !term.IsTerminal(inputFD) {
		return nil, errors.New("password input requires an interactive terminal")
	}
	fmt.Fprint(output, "Password: ")
	password, err := term.ReadPassword(inputFD)
	fmt.Fprintln(output)
	if err != nil {
		return nil, fmt.Errorf("read password: %w", err)
	}
	fmt.Fprint(output, "Confirm password: ")
	confirmation, err := term.ReadPassword(inputFD)
	fmt.Fprintln(output)
	if err != nil {
		clear(password)
		return nil, fmt.Errorf("read password confirmation: %w", err)
	}
	defer clear(confirmation)
	if !bytes.Equal(password, confirmation) {
		clear(password)
		return nil, errors.New("passwords do not match")
	}
	return password, nil
}
