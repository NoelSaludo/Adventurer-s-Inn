package database

import (
	"errors"
	"os"

	supabase "github.com/supabase-community/supabase-go"
)

const (
	supabaseURLKey = "SUPABASE_URL"
	supabaseKeyKey = "SUPABASE_KEY"
)

// NewClient creates a Supabase client using SUPABASE_URL and SUPABASE_KEY.
func NewClient() (*supabase.Client, error) {
	return NewClientWithCredentials(
		os.Getenv(supabaseURLKey),
		os.Getenv(supabaseKeyKey),
	)
}

// NewClientWithCredentials creates a Supabase client with the supplied project
// URL and API key.
func NewClientWithCredentials(url, key string) (*supabase.Client, error) {
	if url == "" {
		return nil, errors.New("SUPABASE_URL is required")
	}
	if key == "" {
		return nil, errors.New("SUPABASE_KEY is required")
	}

	client, err := supabase.NewClient(url, key, nil)
	if err != nil {
		return nil, err
	}

	return client, nil
}
