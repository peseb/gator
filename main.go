package main

import (
	"fmt"

	"github.com/peseb/gator/internal/config"
)

func main() {
	config := config.Read()
	fmt.Printf("Config: %v", config)
}
