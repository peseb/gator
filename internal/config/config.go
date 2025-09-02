package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func Read() Config {
	path := getFilePath()
	fmt.Printf("Path: %s", path)

	bytes, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	var config Config
	err = json.Unmarshal(bytes, &config)
	if err != nil {
		panic(err)
	}

	return config
}

func SetUser(cfg *Config, userName string) {
	cfg.CurrentUserName = userName
	writeConfig(*cfg)
}

func getFilePath() string {
	homedir, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}

	return fmt.Sprintf("%s/%s", homedir, ".gatorconfig.json")
}

func writeConfig(cfg Config) {
	serialized, err := json.Marshal(cfg)
	if err != nil {
		panic(err)
	}

	path := getFilePath()

	// File permissions (read/write by owner, read-only by others)
	filePerms := os.FileMode(0644)
	err = os.WriteFile(path, serialized, filePerms)
	if err != nil {
		panic(err)
	}
}
