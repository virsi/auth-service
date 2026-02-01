package main

import (
	"fmt"
	"github.com/virsi/auth-service/sso/internal/config"
)

func main() {
	// Entry point for the authentication service
	cfg := config.MustLoadConfig()

	fmt.Println("Loaded config:", cfg)
	// logger
	// init app
	// run server
}
