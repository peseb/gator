package main

import (
	"errors"
	"fmt"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.arguments) == 0 {
		return errors.New("command arguments empty")
	}

	name := cmd.arguments[0]
	s.config.SetUser(name)

	fmt.Printf("User login successful\n")
	return nil
}
