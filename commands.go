package main

import "fmt"

type command struct {
	name      string
	arguments []string
}

type commands struct {
	commandToFuncion map[string]func(*state, command) error
}

func (cmds *commands) run(s *state, cmd command) error {
	function, exists := cmds.commandToFuncion[cmd.name]
	if !exists {
		return fmt.Errorf("command '%v' does not exist", cmd.name)
	}

	return function(s, cmd)
}

func (cmds *commands) register(name string, f func(*state, command) error) {
	cmds.commandToFuncion[name] = f
}
