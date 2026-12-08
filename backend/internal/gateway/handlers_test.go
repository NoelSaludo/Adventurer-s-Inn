package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type memoryStore struct {
	records map[string]map[string]map[string]any
}

func newMemoryStore() *memoryStore {
	return &memoryStore{records: map[string]map[string]map[string]any{
		"travelers": {},
		"managers":  {},
	}}
}

func (s *memoryStore) List(_ context.Context, table string) (json.RawMessage, error) {
	rows := make([]map[string]any, 0, len(s.records[table]))
	for _, row := range s.records[table] {
		rows = append(rows, row)
	}
	data, err := json.Marshal(rows)
	return data, err
}

func (s *memoryStore) Get(_ context.Context, table, idColumn, id string) (json.RawMessage, error) {
	row, ok := s.records[table][id]
	if !ok {
		return nil, ErrNotFound
	}
	data, err := json.Marshal(row)
	return data, err
}

func (s *memoryStore) Create(_ context.Context, table string, values map[string]any) (json.RawMessage, error) {
	row := cloneValues(values)
	idColumn := "manager_id"
	if table == "travelers" {
		idColumn = "traveler_id"
	}
	id, ok := row[idColumn].(string)
	if !ok {
		return nil, ErrNotFound
	}
	s.records[table][id] = row
	data, err := json.Marshal(row)
	return data, err
}

func (s *memoryStore) Update(_ context.Context, table, idColumn, id string, values map[string]any) (json.RawMessage, error) {
	if _, ok := s.records[table][id]; !ok {
		return nil, ErrNotFound
	}
	row := cloneValues(values)
	row[idColumn] = id
	s.records[table][id] = row
	data, err := json.Marshal(row)
	return data, err
}

func (s *memoryStore) Delete(_ context.Context, table, idColumn, id string) error {
	if _, ok := s.records[table][id]; !ok {
		return ErrNotFound
	}
	delete(s.records[table], id)
	return nil
}

func cloneValues(values map[string]any) map[string]any {
	row := make(map[string]any, len(values))
	for key, value := range values {
		row[key] = value
	}
	return row
}

func newTestRouter(store Store) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	RegisterRoutes(router, store)
	return router
}

func performRequest(router http.Handler, method, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func TestTouristCollectionAndItemCRUD(t *testing.T) {
	store := newMemoryStore()
	router := newTestRouter(store)

	created := performRequest(router, http.MethodPost, "/tourists", `{"first_name":"Ada","last_name":"Lovelace","phone_number":"123"}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("POST /tourists status = %d, want %d: %s", created.Code, http.StatusCreated, created.Body)
	}
	var response map[string]any
	if err := json.Unmarshal(created.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	touristID, ok := response["traveler_id"].(string)
	if !ok || !uuidPattern.MatchString(touristID) || response["first_name"] != "Ada" {
		t.Fatalf("unexpected create response: %#v", response)
	}
	if _, ok := response["created_at"].(string); !ok {
		t.Fatalf("created_at missing from create response: %#v", response)
	}

	list := performRequest(router, http.MethodGet, "/tourists", "")
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), "Lovelace") {
		t.Fatalf("GET /tourists response = %d %s", list.Code, list.Body)
	}

	itemPath := "/tourists/" + touristID
	item := performRequest(router, http.MethodGet, itemPath, "")
	if item.Code != http.StatusOK || !strings.Contains(item.Body.String(), "Ada") {
		t.Fatalf("GET tourist item response = %d %s", item.Code, item.Body)
	}

	updated := performRequest(router, http.MethodPut, itemPath, `{"first_name":"Ada","last_name":"Byron"}`)
	if updated.Code != http.StatusOK || !strings.Contains(updated.Body.String(), "Byron") {
		t.Fatalf("PUT tourist item response = %d %s", updated.Code, updated.Body)
	}
	if store.records["travelers"][touristID]["phone_number"] != nil {
		t.Fatal("PUT did not clear omitted optional phone_number")
	}

	deleted := performRequest(router, http.MethodDelete, itemPath, "")
	if deleted.Code != http.StatusNoContent {
		t.Fatalf("DELETE tourist item status = %d, want %d", deleted.Code, http.StatusNoContent)
	}
	missing := performRequest(router, http.MethodGet, itemPath, "")
	if missing.Code != http.StatusNotFound {
		t.Fatalf("GET deleted tourist status = %d, want %d", missing.Code, http.StatusNotFound)
	}
}

func TestManagerRoutesAndInputValidation(t *testing.T) {
	store := newMemoryStore()
	router := newTestRouter(store)

	created := performRequest(router, http.MethodPost, "/managers", `{"first_name":"Grace","last_name":"Hopper"}`)
	if created.Code != http.StatusCreated || !strings.Contains(created.Body.String(), "manager_id") {
		t.Fatalf("POST /managers response = %d %s", created.Code, created.Body)
	}
	var manager map[string]any
	if err := json.Unmarshal(created.Body.Bytes(), &manager); err != nil {
		t.Fatalf("decode manager create response: %v", err)
	}
	managerID, ok := manager["manager_id"].(string)
	if !ok || !uuidPattern.MatchString(managerID) {
		t.Fatalf("invalid manager id in response: %#v", manager["manager_id"])
	}
	item := performRequest(router, http.MethodGet, "/managers/"+managerID, "")
	if item.Code != http.StatusOK || !strings.Contains(item.Body.String(), "Grace") {
		t.Fatalf("GET manager item response = %d %s", item.Code, item.Body)
	}

	invalidBody := performRequest(router, http.MethodPost, "/tourists", `{"first_name":"Ada"}`)
	if invalidBody.Code != http.StatusBadRequest {
		t.Fatalf("invalid tourist body status = %d, want %d", invalidBody.Code, http.StatusBadRequest)
	}
	invalidID := performRequest(router, http.MethodGet, "/managers/not-a-uuid", "")
	if invalidID.Code != http.StatusBadRequest {
		t.Fatalf("invalid id status = %d, want %d", invalidID.Code, http.StatusBadRequest)
	}
}

func TestSupabaseAuthMiddleware(t *testing.T) {
	const userID = "0c3f6a8b-1234-4567-89ab-0123456789ab"
	authServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/v1/user" || r.Header.Get("apikey") != "test-api-key" {
			t.Errorf("unexpected auth verification request: %s %v", r.URL.Path, r.Header)
		}
		if r.Header.Get("Authorization") != "Bearer valid-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"` + userID + `"}`))
	}))
	defer authServer.Close()

	router := gin.New()
	router.GET("/protected", SupabaseAuthMiddleware(authServer.URL, "test-api-key"), func(c *gin.Context) {
		userID, ok := AuthenticatedUserID(c)
		if !ok || bearerTokenFromContext(c.Request.Context()) != "valid-token" {
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}
		c.String(http.StatusOK, userID)
	})

	missingToken := httptest.NewRecorder()
	router.ServeHTTP(missingToken, httptest.NewRequest(http.MethodGet, "/protected", nil))
	if missingToken.Code != http.StatusUnauthorized {
		t.Fatalf("missing token status = %d, want %d", missingToken.Code, http.StatusUnauthorized)
	}

	invalidRequest := httptest.NewRequest(http.MethodGet, "/protected", nil)
	invalidRequest.Header.Set("Authorization", "Bearer invalid-token")
	invalidToken := httptest.NewRecorder()
	router.ServeHTTP(invalidToken, invalidRequest)
	if invalidToken.Code != http.StatusUnauthorized {
		t.Fatalf("invalid token status = %d, want %d", invalidToken.Code, http.StatusUnauthorized)
	}

	validRequest := httptest.NewRequest(http.MethodGet, "/protected", nil)
	validRequest.Header.Set("Authorization", "Bearer valid-token")
	validToken := httptest.NewRecorder()
	router.ServeHTTP(validToken, validRequest)
	if validToken.Code != http.StatusOK || validToken.Body.String() != userID {
		t.Fatalf("valid token response = %d %q", validToken.Code, validToken.Body.String())
	}
}

func TestSupabaseStoreForwardsBearerToken(t *testing.T) {
	postgrestServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/v1/managers" {
			t.Errorf("request path = %q, want /rest/v1/managers", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer manager-token" {
			t.Errorf("authorization = %q, want the manager bearer token", r.Header.Get("Authorization"))
		}
		if r.Header.Get("apikey") != "test-api-key" {
			t.Errorf("apikey = %q, want the configured API key", r.Header.Get("apikey"))
		}
		_, _ = w.Write([]byte("[]"))
	}))
	defer postgrestServer.Close()

	store := NewSupabaseStore(postgrestServer.URL, "test-api-key")
	if _, err := store.List(context.Background(), "managers"); err == nil {
		t.Fatal("list managers without an authenticated token succeeded")
	}
	ctx := context.WithValue(context.Background(), bearerTokenContextKey{}, "manager-token")
	result, err := store.List(ctx, "managers")
	if err != nil {
		t.Fatalf("list managers: %v", err)
	}
	if string(result) != "[]" {
		t.Fatalf("list managers response = %q, want []", result)
	}
}
