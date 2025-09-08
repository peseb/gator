package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/peseb/gator/internal/database"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return errors.New("command arguments empty")
	}

	name := cmd.arguments[0]

	_, err := s.db.GetUser(context.Background(), name)
	if err != nil {
		return fmt.Errorf("user with name '%s' does not exist", name)
	}
	s.cfg.SetUser(name)

	fmt.Printf("User login successful\n")
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return errors.New("command arguments empty")
	}

	name := cmd.arguments[0]
	_, err := s.db.GetUser(context.Background(), name)
	if err == nil {
		return fmt.Errorf("user with name '%s' already exists", name)
	}

	user, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      name,
	})
	if err != nil {
		return fmt.Errorf("unable to create user with name '%s'", name)
	}

	s.cfg.SetUser(user.Name)
	fmt.Printf("User created successful. Name: %s\n", user.Name)
	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return fmt.Errorf("command not successful")
	}
	fmt.Printf("reset successful.\n")
	return nil
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("command not successful")
	}

	for _, user := range users {
		line := ""
		if user.Name == s.cfg.CurrentUserName {
			line = fmt.Sprintf("* %s (current)\n", user.Name)
		} else {
			line = fmt.Sprintf("* %s\n", user.Name)

		}
		fmt.Printf("%s", line)
	}
	return nil
}
