package gateway

import (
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

func (s *memoryStore) List(table string) (json.RawMessage, error) {
	rows := make([]map[string]any, 0, len(s.records[table]))
	for _, row := range s.records[table] {
		rows = append(rows, row)
	}
	data, err := json.Marshal(rows)
	return data, err
}

func (s *memoryStore) Get(table, idColumn, id string) (json.RawMessage, error) {
	row, ok := s.records[table][id]
	if !ok {
		return nil, ErrNotFound
	}
	data, err := json.Marshal(row)
	return data, err
}

func (s *memoryStore) Create(table string, values map[string]any) (json.RawMessage, error) {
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

func (s *memoryStore) Update(table, idColumn, id string, values map[string]any) (json.RawMessage, error) {
	if _, ok := s.records[table][id]; !ok {
		return nil, ErrNotFound
	}
	row := cloneValues(values)
	row[idColumn] = id
	s.records[table][id] = row
	data, err := json.Marshal(row)
	return data, err
}

func (s *memoryStore) Delete(table, idColumn, id string) error {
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
