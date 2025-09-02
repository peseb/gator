package main

import (
	"fmt"

	"github.com/peseb/gator/internal/config"
)

func main() {
	cfg := config.Read()
	fmt.Printf("Config: %v", cfg)
	config.SetUser(&cfg, "Petter")

	cfg2 := config.Read()
	fmt.Printf("Config2: %v", cfg2)
}
