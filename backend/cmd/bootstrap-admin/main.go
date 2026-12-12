package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"vaultech/internal/auth"
	"vaultech/internal/config"
	"vaultech/internal/database"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.LoadFromEnv()
	if err != nil {
		return err
	}
	username := os.Getenv("ADMIN_USERNAME")
	email := os.Getenv("ADMIN_EMAIL")
	password := os.Getenv("ADMIN_PASSWORD")
	security := auth.DefaultSecurityConfig(true)
	if username == "" || email == "" || password == "" {
		return errors.New("ADMIN_USERNAME, ADMIN_EMAIL, and ADMIN_PASSWORD are required")
	}
	if err := auth.ValidatePassword(password, username, email, security); err != nil {
		return errors.New("ADMIN_PASSWORD does not satisfy the password policy")
	}
	hash, err := auth.HashPassword(password, security)
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}
	pool, err := database.NewPool(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	_, err = auth.NewPostgresStore(pool).BootstrapAdmin(context.Background(), auth.NewAccount{
		Username: username, UsernameNorm: auth.NormalizeIdentifier(username),
		Email: email, EmailNorm: auth.NormalizeIdentifier(email), PasswordHash: hash,
		Role: auth.RoleAdmin,
	})
	if errors.Is(err, auth.ErrAlreadyUsed) {
		return errors.New("an administrator already exists; bootstrap is one-time")
	}
	if err != nil {
		return fmt.Errorf("create bootstrap administrator: %w", err)
	}
	fmt.Println("bootstrap administrator created")
	return nil
}
