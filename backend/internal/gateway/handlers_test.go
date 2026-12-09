package gateway

import (
	reservationpb "adventurers-inn.com/m/internal/proto/reservation"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type memoryStore struct {
	records map[string]map[string]map[string]any
}

func newMemoryStore() *memoryStore {
	return &memoryStore{records: map[string]map[string]map[string]any{
		"travelers":            {},
		"managers":             {},
		"properties":           {},
		"rented_properties":    {},
		"reservation_requests": {},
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

func (s *memoryStore) ListReservationRequestsPage(
	_ context.Context,
	offset, limit int,
	ascending bool,
) (json.RawMessage, int64, error) {
	rows := make([]map[string]any, 0, len(s.records["reservation_requests"]))
	for _, row := range s.records["reservation_requests"] {
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool {
		if ascending {
			return rows[i]["id"].(int) < rows[j]["id"].(int)
		}
		return rows[i]["id"].(int) > rows[j]["id"].(int)
	})
	total := int64(len(rows))
	if offset >= len(rows) {
		rows = rows[:0]
	} else {
		end := min(offset+limit, len(rows))
		rows = rows[offset:end]
	}
	data, err := json.Marshal(rows)
	return data, total, err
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
	RegisterRoutes(router, store, nil)
	return router
}

type reservationRequestServiceStub struct {
	response *reservationpb.GetReservationRequestsResponse
	err      error
	request  *reservationpb.GetReservationRequestsRequest
	ctx      context.Context
}

func (s *reservationRequestServiceStub) GetReservationRequests(
	ctx context.Context,
	request *reservationpb.GetReservationRequestsRequest,
	_ ...grpc.CallOption,
) (*reservationpb.GetReservationRequestsResponse, error) {
	s.request = request
	s.ctx = ctx
	return s.response, s.err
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

func TestPropertyCollectionList(t *testing.T) {
	store := newMemoryStore()
	store.records["properties"]["property-id"] = map[string]any{
		"property_id":  "property-id",
		"title":        "Test property",
		"address":      "1 Test Street",
		"availability": false,
		"type":         "Apartment",
	}
	store.records["properties"]["available-id"] = map[string]any{
		"property_id":  "available-id",
		"title":        "Available property",
		"availability": true,
		"type":         "Hotel room",
	}
	router := newTestRouter(store)

	response := performRequest(router, http.MethodGet, "/properties", "")
	if response.Code != http.StatusOK {
		t.Fatalf("GET /properties status = %d, want %d: %s", response.Code, http.StatusOK, response.Body)
	}
	if !strings.Contains(response.Body.String(), "Test property") {
		t.Fatalf("GET /properties response = %s, expected property row", response.Body)
	}

	filtered := performRequest(router, http.MethodGet, "/properties?is_rented=true&type=apartment", "")
	if filtered.Code != http.StatusOK || !strings.Contains(filtered.Body.String(), "property-id") || strings.Contains(filtered.Body.String(), "available-id") {
		t.Fatalf("filtered GET /properties response = %d %s", filtered.Code, filtered.Body)
	}

	invalidFilter := performRequest(router, http.MethodGet, "/properties?is_rented=maybe", "")
	if invalidFilter.Code != http.StatusBadRequest {
		t.Fatalf("invalid property filter status = %d, want %d", invalidFilter.Code, http.StatusBadRequest)
	}
}

func TestReservationCollectionList(t *testing.T) {
	store := newMemoryStore()
	store.records["rented_properties"]["reservation-id"] = map[string]any{
		"rent_id":     "reservation-id",
		"property_id": 12,
		"traveler_id": 34,
		"checkin_at":  "2026-12-10T14:00:00Z",
		"checkout_at": "2026-12-12T10:00:00Z",
	}
	router := newTestRouter(store)

	response := performRequest(router, http.MethodGet, "/reservations", "")
	if response.Code != http.StatusOK {
		t.Fatalf("GET /reservations status = %d, want %d: %s", response.Code, http.StatusOK, response.Body)
	}
	if !strings.Contains(response.Body.String(), "reservation-id") {
		t.Fatalf("GET /reservations response = %s, expected reservation row", response.Body)
	}
}

func TestReservationRequestsPageRoute(t *testing.T) {
	store := newMemoryStore()
	for id := 1; id <= 12; id++ {
		key := strconv.Itoa(id)
		store.records["reservation_requests"][key] = map[string]any{
			"id":             id,
			"reservation_id": id + 100,
			"source":         "Booking.com",
			"request_text":   "Request " + key,
			"created_at":     "2026-12-08T10:00:00Z",
		}
	}
	router := newTestRouter(store)

	var result struct {
		Requests []map[string]any `json:"requests"`
		Page     int              `json:"page"`
		PageSize int              `json:"page_size"`
		Sort     string           `json:"sort"`
		Total    int              `json:"total"`
	}
	firstPage := performRequest(router, http.MethodGet, "/reservation-requests", "")
	if firstPage.Code != http.StatusOK {
		t.Fatalf("GET first reservation request page status = %d, want %d: %s", firstPage.Code, http.StatusOK, firstPage.Body)
	}
	if err := json.Unmarshal(firstPage.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode first reservation request page: %v", err)
	}
	if result.Page != 1 || result.PageSize != 10 || result.Sort != "desc" || result.Total != 12 || len(result.Requests) != 10 {
		t.Fatalf("unexpected first-page metadata or row count: %#v", result)
	}

	response := performRequest(router, http.MethodGet, "/reservation-requests?page=2", "")
	if response.Code != http.StatusOK {
		t.Fatalf("GET reservation request page status = %d, want %d: %s", response.Code, http.StatusOK, response.Body)
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode reservation request page: %v", err)
	}
	if result.Page != 2 || result.PageSize != 10 || result.Total != 12 || len(result.Requests) != 2 {
		t.Fatalf("unexpected page metadata or row count: %#v", result)
	}
	if result.Requests[0]["id"] != float64(2) || result.Requests[1]["id"] != float64(1) {
		t.Fatalf("page rows are not ordered newest first: %#v", result.Requests)
	}

	ascending := performRequest(router, http.MethodGet, "/reservation-requests?sort=asc", "")
	if err := json.Unmarshal(ascending.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode ascending reservation request page: %v", err)
	}
	if ascending.Code != http.StatusOK || result.Sort != "asc" || result.Requests[0]["id"] != float64(1) {
		t.Fatalf("ascending reservation request page = %d %#v", ascending.Code, result)
	}

	for _, query := range []string{"page=0", "page=-1", "page=invalid", "sort=unexpected"} {
		invalid := performRequest(router, http.MethodGet, "/reservation-requests?"+query, "")
		if invalid.Code != http.StatusBadRequest {
			t.Errorf("GET reservation request query %q status = %d, want %d", query, invalid.Code, http.StatusBadRequest)
		}
	}
}

func TestReservationRequestsRoute(t *testing.T) {
	const reservationID = "123e4567-e89b-12d3-a456-426614174000"
	service := &reservationRequestServiceStub{
		response: &reservationpb.GetReservationRequestsResponse{
			Status: &reservationpb.Status{HttpStatus: http.StatusOK},
			Requests: []*reservationpb.ReservationRequest{{
				Id:            4,
				ReservationId: 12,
				Source:        "Booking.com",
				RequestText:   "Late check-in",
				CreatedAt:     "2026-12-08T10:00:00Z",
			}},
		},
	}
	gin.SetMode(gin.TestMode)
	router := gin.New()
	RegisterRoutes(router, newMemoryStore(), service)

	response := performRequest(router, http.MethodGet, "/reservation-requests/"+reservationID, "")
	if response.Code != http.StatusOK {
		t.Fatalf("GET reservation-requests status = %d, want %d: %s", response.Code, http.StatusOK, response.Body)
	}
	if service.request == nil || service.request.GetReservationId() != reservationID {
		t.Fatalf("reservation service received request %#v, want reservation ID %q", service.request, reservationID)
	}
	if !strings.Contains(response.Body.String(), "Late check-in") ||
		!strings.Contains(response.Body.String(), "Booking.com") {
		t.Fatalf("GET reservation requests response = %s", response.Body)
	}

	legacy := performRequest(router, http.MethodGet, "/reservations/"+reservationID+"/requests", "")
	if legacy.Code != http.StatusOK {
		t.Fatalf("GET legacy reservation requests status = %d, want %d", legacy.Code, http.StatusOK)
	}

	invalid := performRequest(router, http.MethodGet, "/reservation-requests/not-a-uuid", "")
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("invalid reservation request status = %d, want %d", invalid.Code, http.StatusBadRequest)
	}
}

func TestReservationRequestsRouteReturnsEmptyArray(t *testing.T) {
	const reservationID = "123e4567-e89b-12d3-a456-426614174000"
	service := &reservationRequestServiceStub{
		response: &reservationpb.GetReservationRequestsResponse{
			Status: &reservationpb.Status{HttpStatus: http.StatusOK},
		},
	}
	gin.SetMode(gin.TestMode)
	router := gin.New()
	RegisterRoutes(router, newMemoryStore(), service)

	response := performRequest(router, http.MethodGet, "/reservations/"+reservationID+"/requests", "")
	if response.Code != http.StatusOK {
		t.Fatalf("GET reservation requests status = %d, want %d: %s", response.Code, http.StatusOK, response.Body)
	}
	if strings.TrimSpace(response.Body.String()) != "[]" {
		t.Fatalf("GET empty reservation requests response = %q, want []", response.Body.String())
	}
}

func TestReservationRequestsRouteForwardsAuthenticatedUserToken(t *testing.T) {
	const reservationID = "123e4567-e89b-12d3-a456-426614174000"
	service := &reservationRequestServiceStub{
		response: &reservationpb.GetReservationRequestsResponse{
			Status: &reservationpb.Status{HttpStatus: http.StatusOK},
		},
	}
	gin.SetMode(gin.TestMode)
	router := gin.New()
	RegisterRoutes(router, newMemoryStore(), service)

	request := httptest.NewRequest(
		http.MethodGet,
		"/reservations/"+reservationID+"/requests",
		nil,
	).WithContext(context.WithValue(
		context.Background(),
		bearerTokenContextKey{},
		"manager-token",
	))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("GET reservation requests status = %d, want %d", response.Code, http.StatusOK)
	}
	outgoing, ok := metadata.FromOutgoingContext(service.ctx)
	if !ok || len(outgoing.Get("authorization")) != 1 ||
		outgoing.Get("authorization")[0] != "Bearer manager-token" {
		t.Fatalf("outgoing gRPC authorization = %v, want manager bearer token", outgoing.Get("authorization"))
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

func TestSupabaseStorePropertyListIncludesType(t *testing.T) {
	const selectedColumns = "property_id,manager_id,type,title,description,address,rate,amenities,availability,occupancy,tp_reference,image_url,created_at"
	postgrestServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/v1/properties" {
			t.Errorf("request path = %q, want /rest/v1/properties", r.URL.Path)
		}
		if selected := r.URL.Query().Get("select"); selected != selectedColumns {
			t.Errorf("selected columns = %q, want %q", selected, selectedColumns)
		}
		_, _ = w.Write([]byte(`[{"property_id":"00000000-0000-4000-8000-000000000001","type":"apartment"}]`))
	}))
	defer postgrestServer.Close()

	store := NewSupabaseStore(postgrestServer.URL, "test-api-key")
	ctx := context.WithValue(context.Background(), bearerTokenContextKey{}, "manager-token")
	result, err := store.List(ctx, "properties")
	if err != nil {
		t.Fatalf("list properties: %v", err)
	}
	if !strings.Contains(string(result), `"type":"apartment"`) {
		t.Fatalf("property list response = %q, expected type column", result)
	}
}

func TestSupabaseStoreListsReservationRequestPage(t *testing.T) {
	seenOrders := map[string]bool{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/v1/reservation_requests" {
			t.Errorf("request path = %q, want /rest/v1/reservation_requests", r.URL.Path)
		}
		query := r.URL.Query()
		orderBy := query.Get("order")
		seenOrders[orderBy] = true
		if query.Get("select") != "id,reservation_id,source,external_request_id,request_text,created_at" ||
			query.Get("offset") != "10" ||
			query.Get("limit") != "10" ||
			(orderBy != "created_at.desc.nullslast,id.desc.nullslast" &&
				orderBy != "created_at.asc.nullslast,id.asc.nullslast") {
			t.Errorf("unexpected reservation request page query: %s", r.URL.RawQuery)
		}
		if !strings.Contains(r.Header.Get("Prefer"), "count=exact") {
			t.Errorf("Prefer header = %q, want exact count", r.Header.Get("Prefer"))
		}
		w.Header().Set("Content-Range", "10-19/23")
		_, _ = w.Write([]byte(`[{"id":13,"reservation_id":42,"source":"Booking.com","request_text":"Late check-in","created_at":"2026-12-08T10:00:00Z"}]`))
	}))
	defer server.Close()

	store := NewSupabaseStore(server.URL, "test-key")
	ctx := context.WithValue(context.Background(), bearerTokenContextKey{}, "manager-token")
	result, total, err := store.ListReservationRequestsPage(ctx, 10, 10, false)
	if err != nil {
		t.Fatalf("ListReservationRequestsPage() error = %v", err)
	}
	if total != 23 || !strings.Contains(string(result), `"id":13`) {
		t.Fatalf("page result = %s, total = %d", result, total)
	}
	if _, _, err := store.ListReservationRequestsPage(ctx, 10, 10, true); err != nil {
		t.Fatalf("ListReservationRequestsPage() ascending error = %v", err)
	}
	if !seenOrders["created_at.desc.nullslast,id.desc.nullslast"] ||
		!seenOrders["created_at.asc.nullslast,id.asc.nullslast"] {
		t.Fatalf("reservation request sort orders were not both sent: %#v", seenOrders)
	}
}
