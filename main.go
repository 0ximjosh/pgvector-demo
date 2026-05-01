package main

import (
	"pgvector-demo/cmd"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env if present; silently ignore if it doesn't exist.
	_ = godotenv.Load()
	cmd.Execute()
}
