package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/supabase-community/postgrest-go"
	supabase "github.com/supabase-community/supabase-go"
)

type SupabaseStore struct {
	url         string
	key         string
	imageBucket string
}

func NewSupabaseStore(url, key string, imageBucket ...string) *SupabaseStore {
	bucket := "property-images"
	if len(imageBucket) > 0 && strings.TrimSpace(imageBucket[0]) != "" {
		bucket = strings.TrimSpace(imageBucket[0])
	}
	return &SupabaseStore{url: url, key: key, imageBucket: bucket}
}

func (s *SupabaseStore) UploadPropertyImage(
	ctx context.Context,
	userID, contentType string,
	data []byte,
) (string, error) {
	token := bearerTokenFromContext(ctx)
	if token == "" {
		return "", errors.New("missing authenticated user token")
	}
	objectID, err := newUUID()
	if err != nil {
		return "", fmt.Errorf("generate property image id: %w", err)
	}
	extension, ok := map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/gif":  ".gif",
		"image/webp": ".webp",
	}[contentType]
	if !ok {
		return "", fmt.Errorf("unsupported property image content type %q", contentType)
	}

	objectPath := userID + "/" + objectID + extension
	objectURL := strings.TrimRight(s.url, "/") + "/storage/v1/object/" +
		url.PathEscape(s.imageBucket) + "/" + objectPath
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, objectURL, bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("create property image upload request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("apikey", s.key)
	request.Header.Set("Content-Type", contentType)
	request.Header.Set("Cache-Control", "3600")

	client := &http.Client{Timeout: 30 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("upload property image to storage: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
		return "", fmt.Errorf("storage upload returned HTTP %d", response.StatusCode)
	}

	return strings.TrimRight(s.url, "/") + "/storage/v1/object/public/" +
		url.PathEscape(s.imageBucket) + "/" + objectPath, nil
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

func (s *SupabaseStore) ListReservationRequestsPage(
	ctx context.Context,
	offset, limit int,
	ascending bool,
) (json.RawMessage, int64, error) {
	client, err := s.clientFor(ctx)
	if err != nil {
		return nil, 0, err
	}
	order := &postgrest.OrderOpts{Ascending: ascending}
	data, count, err := client.From("reservation_requests").
		Select("id,reservation_id,source,external_request_id,request_text,created_at", "exact", false).
		Order("created_at", order).
		Order("id", order).
		Range(offset, offset+limit-1, "").
		Execute()
	if err != nil {
		return nil, 0, err
	}
	return json.RawMessage(data), count, nil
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
