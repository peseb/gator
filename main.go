package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/peseb/gator/internal/config"
	"github.com/peseb/gator/internal/database"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

func main() {
	cfg := config.Read()
	db, err := sql.Open("postgres", cfg.DbUrl)
	if err != nil {
		os.Exit(1)
	}

	dbQueries := database.New(db)
	s := state{cfg: &cfg, db: dbQueries}

	cmds := commands{
		commandToFuncion: make(map[string]func(*state, command) error),
	}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerRss)
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFeedFollow))
	cmds.register("unfollow", middlewareLoggedIn(handlerFeedUnFollow))
	cmds.register("following", middlewareLoggedIn(handlerFeedFollows))

	input := os.Args
	if len(input) < 2 {
		log.Fatal("Usage: cli <command> [args...]")
	}

	cmd := command{
		name:      input[1],
		arguments: input[2:],
	}
	err = cmds.run(&s, cmd)
	if err != nil {
		log.Fatal(err)
	}
}
