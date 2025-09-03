package main

import (
	"log"
	"os"

	"github.com/peseb/gator/internal/config"
)

type state struct {
	config config.Config
}

func main() {
	cfg := config.Read()
	s := state{config: cfg}

	cmds := commands{
		commandToFuncion: make(map[string]func(*state, command) error),
	}
	cmds.register("login", handlerLogin)

	input := os.Args
	if len(input) < 2 {
		log.Fatal("Usage: cli <command> [args...]")
	}

	cmd := command{
		name:      input[1],
		arguments: input[2:],
	}
	err := cmds.run(&s, cmd)
	if err != nil {
		log.Fatal(err)
	}
}
