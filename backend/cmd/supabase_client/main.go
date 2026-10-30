package main

import (
	"os"

	"github.com/joho/godotenv"
	sp "github.com/supabase-community/supabase-go"
)

func main() {
	err := godotenv.Load(".env.local")
	if err != nil {
		panic("Failed to load .env.local file")
	}

	supabaseURL := os.Getenv("SUPABASE_URL")
	supabaseKey := os.Getenv("SUPABASE_KEY")

	client, err := sp.NewClient(supabaseURL, supabaseKey, nil)
	if err != nil {
		panic(err)
	}

	if client == nil {
		panic("Failed to create Supabase client")
	}
}
