package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	supabase "github.com/supabase-community/supabase-go"
)

type SupabaseStore struct {
	url string
	key string
}

func NewSupabaseStore(url, key string) *SupabaseStore {
	return &SupabaseStore{url: url, key: key}
}

func (s *SupabaseStore) clientFor(ctx context.Context) (*supabase.Client, error) {
	token := bearerTokenFromContext(ctx)
	if token == "" {
		return nil, errors.New("missing authenticated user token")
	}
	return supabase.NewClient(s.url, s.key, &supabase.ClientOptions{
		Headers: map[string]string{"Authorization": "Bearer " + token},
	})
}

func (s *SupabaseStore) List(ctx context.Context, table string) (json.RawMessage, error) {
	client, err := s.clientFor(ctx)
	if err != nil {
		return nil, err
	}
	columns := "*"
	if table == "properties" {
		columns = "property_id,manager_id,type,title,description,address,rate,amenities,availability,occupancy,tp_reference,image_url,created_at"
	}
	data, _, err := client.From(table).Select(columns, "", false).Execute()
	if err != nil {
		return nil, err
	}
	return json.RawMessage(data), nil
}

func (s *SupabaseStore) Get(ctx context.Context, table, idColumn, id string) (json.RawMessage, error) {
	client, err := s.clientFor(ctx)
	if err != nil {
		return nil, err
	}
	data, _, err := client.From(table).Select("*", "", false).Eq(idColumn, id).Execute()
	if err != nil {
		return nil, err
	}
	return firstRow(data)
}

func (s *SupabaseStore) Create(ctx context.Context, table string, values map[string]any) (json.RawMessage, error) {
	client, err := s.clientFor(ctx)
	if err != nil {
		return nil, err
	}
	data, _, err := client.From(table).Insert(values, false, "", "representation", "").Execute()
	if err != nil {
		return nil, err
	}
	row, err := firstRow(data)
	if errors.Is(err, ErrNotFound) {
		return nil, errors.New("insert did not return a row")
	}
	return row, err
}

func (s *SupabaseStore) Update(ctx context.Context, table, idColumn, id string, values map[string]any) (json.RawMessage, error) {
	client, err := s.clientFor(ctx)
	if err != nil {
		return nil, err
	}
	data, _, err := client.From(table).Update(values, "representation", "").Eq(idColumn, id).Execute()
	if err != nil {
		return nil, err
	}
	return firstRow(data)
}

func (s *SupabaseStore) Delete(ctx context.Context, table, idColumn, id string) error {
	client, err := s.clientFor(ctx)
	if err != nil {
		return err
	}
	data, _, err := client.From(table).Delete("representation", "").Eq(idColumn, id).Execute()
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
