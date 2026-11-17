package gateway

import (
	"encoding/json"
	"errors"
	"fmt"

	supabase "github.com/supabase-community/supabase-go"
)

type SupabaseStore struct {
	client *supabase.Client
}

func NewSupabaseStore(client *supabase.Client) *SupabaseStore {
	return &SupabaseStore{client: client}
}

func (s *SupabaseStore) List(table string) (json.RawMessage, error) {
	data, _, err := s.client.From(table).Select("*", "", false).Execute()
	if err != nil {
		return nil, err
	}
	return json.RawMessage(data), nil
}

func (s *SupabaseStore) Get(table, idColumn, id string) (json.RawMessage, error) {
	data, _, err := s.client.From(table).Select("*", "", false).Eq(idColumn, id).Execute()
	if err != nil {
		return nil, err
	}
	return firstRow(data)
}

func (s *SupabaseStore) Create(table string, values map[string]any) (json.RawMessage, error) {
	data, _, err := s.client.From(table).Insert(values, false, "", "representation", "").Execute()
	if err != nil {
		return nil, err
	}
	row, err := firstRow(data)
	if errors.Is(err, ErrNotFound) {
		return nil, errors.New("insert did not return a row")
	}
	return row, err
}

func (s *SupabaseStore) Update(table, idColumn, id string, values map[string]any) (json.RawMessage, error) {
	data, _, err := s.client.From(table).Update(values, "representation", "").Eq(idColumn, id).Execute()
	if err != nil {
		return nil, err
	}
	return firstRow(data)
}

func (s *SupabaseStore) Delete(table, idColumn, id string) error {
	data, _, err := s.client.From(table).Delete("representation", "").Eq(idColumn, id).Execute()
	if err != nil {
		return err
	}
	_, err = firstRow(data)
	return err
}

func firstRow(data []byte) (json.RawMessage, error) {
	var rows []json.RawMessage
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, fmt.Errorf("decode database response: %w", err)
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	return rows[0], nil
}
