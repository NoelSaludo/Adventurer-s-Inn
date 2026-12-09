package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	db "adventurers-inn.com/m/internal/database"
	"adventurers-inn.com/m/internal/model"
	pb "adventurers-inn.com/m/internal/proto/supabase"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/supabase-community/supabase-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
)

type reservationRequestRepositoryStub struct {
	travelerRepository
	requests    []model.ReservationRequestDB
	reservation *model.RentedPropertyDB
}

func (r reservationRequestRepositoryStub) GetRentedProperty(context.Context, string) (*model.RentedPropertyDB, error) {
	return r.reservation, nil
}

func (r reservationRequestRepositoryStub) ListReservationRequests(context.Context, int64) ([]model.ReservationRequestDB, error) {
	return r.requests, nil
}

func TestGetReservationRequestsMapsRepositoryRows(t *testing.T) {
	createdAt := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	server := NewSupabaseServer(reservationRequestRepositoryStub{
		requests: []model.ReservationRequestDB{{
			ID:                8,
			ReservationID:     42,
			Source:            "Booking.com",
			ExternalRequestID: "external-8",
			RequestText:       "Late check-in",
			CreatedAt:         createdAt,
		}},
	})

	response, err := server.GetReservationRequests(
		context.Background(),
		&pb.ReservationRequestsQuery{ReservationId: 42},
	)
	if err != nil {
		t.Fatalf("GetReservationRequests() error = %v", err)
	}
	if response.GetStatus().GetHttpStatus() != 200 || len(response.GetRequests()) != 1 {
		t.Fatalf("unexpected response: %#v", response)
	}
	request := response.GetRequests()[0]
	if request.GetId() != 8 || request.GetReservationId() != 42 ||
		request.GetRequestText() != "Late check-in" ||
		request.GetCreatedAt() != "2026-12-08T10:00:00Z" {
		t.Fatalf("unexpected mapped request: %#v", request)
	}
}

func TestGetRentedPropRPCIsImplemented(t *testing.T) {
	const reservationID = "123e4567-e89b-12d3-a456-426614174000"
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	pb.RegisterSupabaseServiceServer(server, NewSupabaseServer(reservationRequestRepositoryStub{
		reservation: &model.RentedPropertyDB{
			Id:     42,
			RentId: uuid.MustParse(reservationID),
		},
	}))
	go func() {
		_ = server.Serve(listener)
	}()
	t.Cleanup(server.Stop)

	connection, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return listener.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("create gRPC client: %v", err)
	}
	t.Cleanup(func() { _ = connection.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	response, err := pb.NewSupabaseServiceClient(connection).GetRentedProp(
		ctx,
		&pb.RentedPropID{Val: reservationID},
	)
	if err != nil {
		t.Fatalf("GetRentedProp RPC error = %v", err)
	}
	if response.GetStatus().GetHttpStatus() != 200 || len(response.GetRentedProps()) != 1 ||
		response.GetRentedProps()[0].GetDatabaseId() != 42 {
		t.Fatalf("unexpected GetRentedProp response: %#v", response)
	}
}

func TestSupabaseRepositoryResolvesReservationDatabaseID(t *testing.T) {
	const reservationID = "123e4567-e89b-12d3-a456-426614174000"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/v1/rented_properties" || r.URL.Query().Get("rent_id") != "eq."+reservationID {
			t.Errorf("unexpected reservation query: %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		if r.Header.Get("Authorization") != "Bearer manager-token" {
			t.Errorf("authorization = %q, want manager bearer token", r.Header.Get("Authorization"))
		}
		_, _ = w.Write([]byte(`[{"id":42,"rent_id":"` + reservationID + `","property_id":7,"traveler_id":11,"rented_at":"2026-12-08T10:00:00Z","checkin_at":"2026-12-10T10:00:00Z","checkout_at":"2026-12-11T10:00:00Z","created_at":"2026-12-08T10:00:00Z"}]`))
	}))
	defer server.Close()

	client, err := supabase.NewClient(server.URL, "test-key", nil)
	if err != nil {
		t.Fatalf("create Supabase client: %v", err)
	}
	repository := newSupabaseRepository(client, server.URL, "test-key")
	ctx := metadata.NewIncomingContext(
		context.Background(),
		metadata.Pairs("authorization", "Bearer manager-token"),
	)
	reservation, err := repository.GetRentedProperty(ctx, reservationID)
	if err != nil {
		t.Fatalf("GetRentedProperty() error = %v", err)
	}
	if reservation.Id != 42 || reservation.RentId.String() != reservationID {
		t.Fatalf("unexpected reservation row: %#v", reservation)
	}
}

func TestSupabaseRepositoryListsReservationRequests(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/v1/reservation_requests" ||
			r.URL.Query().Get("reservation_id") != "eq.42" {
			t.Errorf("unexpected request query: %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		if r.Header.Get("Authorization") != "Bearer manager-token" {
			t.Errorf("authorization = %q, want manager bearer token", r.Header.Get("Authorization"))
		}
		if r.Header.Get("apikey") != "test-key" {
			t.Errorf("apikey = %q, want publishable API key", r.Header.Get("apikey"))
		}
		_, _ = w.Write([]byte(`[{"id":8,"reservation_id":42,"source":"Booking.com","external_request_id":"external-8","request_text":"Late check-in","created_at":"2026-12-08T10:00:00Z"}]`))
	}))
	defer server.Close()

	client, err := supabase.NewClient(server.URL, "test-key", nil)
	if err != nil {
		t.Fatalf("create Supabase client: %v", err)
	}
	repository := newSupabaseRepository(client, server.URL, "test-key")
	ctx := metadata.NewIncomingContext(
		context.Background(),
		metadata.Pairs("authorization", "Bearer manager-token"),
	)
	requests, err := repository.ListReservationRequests(ctx, 42)
	if err != nil {
		t.Fatalf("ListReservationRequests() error = %v", err)
	}
	if len(requests) != 1 || requests[0].ID != 8 || requests[0].RequestText != "Late check-in" {
		t.Fatalf("unexpected request rows: %#v", requests)
	}
}

func TestSupabaseCRUD(t *testing.T) {
	client := testSupabaseClient(t)
	suffix := uuid.NewString()
	managerID := uuid.NewString()
	propertyID := uuid.NewString()
	rentID := uuid.NewString()
	paymentID := uuid.NewString()
	now := time.Now().UTC().Format(time.RFC3339)

	var managerRows, travelerRows, propertyRows, rentedRows, paymentRows []map[string]any
	var managerNumericID, travelerNumericID, propertyNumericID, rentedNumericID string

	t.Cleanup(func() {
		cleanupRow(client, "payments", "payment_id", paymentID)
		cleanupRow(client, "rented_properties", "rent_id", rentID)
		cleanupRow(client, "properties", "property_id", propertyID)
		if travelerNumericID != "" {
			cleanupRow(client, "travelers", "id", travelerNumericID)
		}
		cleanupRow(client, "managers", "manager_id", managerID)
	})

	insertRow(t, client, "managers", map[string]any{
		"manager_id": managerID, "first_name": "Integration", "last_name": suffix, "created_at": now,
	})
	selectRows(t, client, "managers", "manager_id", managerID, &managerRows)
	managerNumericID = rowID(t, managerRows, "manager")

	updateRow(t, client, "managers", "manager_id", managerID, map[string]any{"first_name": "Updated"})
	managerRows = nil
	selectRows(t, client, "managers", "manager_id", managerID, &managerRows)
	if managerRows[0]["first_name"] != "Updated" {
		t.Fatalf("manager was not updated: %#v", managerRows[0])
	}

	insertRow(t, client, "travelers", map[string]any{
		"first_name": "Integration", "last_name": suffix,
		"physical_address": "1 Supabase Way", "phone_number": "555-" + suffix[:8], "created_at": now,
	})
	selectRows(t, client, "travelers", "phone_number", "555-"+suffix[:8], &travelerRows)
	travelerNumericID = rowID(t, travelerRows, "traveler")

	updateRow(t, client, "travelers", "id", travelerNumericID, map[string]any{"first_name": "Updated"})
	travelerRows = nil
	selectRows(t, client, "travelers", "id", travelerNumericID, &travelerRows)
	if travelerRows[0]["first_name"] != "Updated" {
		t.Fatalf("traveler was not updated: %#v", travelerRows[0])
	}

	insertRow(t, client, "properties", map[string]any{
		"property_id": propertyID, "title": "Integration Property", "description": "Supabase CRUD test",
		"address": "2 Supabase Way", "rate": 125.5, "amenities": []string{"Wi-Fi"},
		"availability": true, "occupancy": 2, "tp_reference": suffix, "image_url": []string{},
		"manager_id": managerNumericID, "created_at": now,
	})
	selectRows(t, client, "properties", "property_id", propertyID, &propertyRows)
	propertyNumericID = rowID(t, propertyRows, "property")

	insertRow(t, client, "rented_properties", map[string]any{
		"rent_id": rentID, "property_id": propertyNumericID, "traveler_id": travelerNumericID,
		"rented_at": now, "checkin_at": now, "checkout_at": now, "created_at": now,
	})
	selectRows(t, client, "rented_properties", "rent_id", rentID, &rentedRows)
	rentedNumericID = rowID(t, rentedRows, "rented property")

	insertRow(t, client, "payments", map[string]any{
		"payment_id": paymentID, "rent_id": rentedNumericID, "payment_provider": "Integration",
		"payment_method": "Card", "amount": 125.5, "discount": 10.0, "status": "paid",
	})
	selectRows(t, client, "payments", "payment_id", paymentID, &paymentRows)
	if len(paymentRows) != 1 || paymentRows[0]["status"] != "paid" {
		t.Fatalf("payment was not created: %#v", paymentRows)
	}

	updateRow(t, client, "payments", "payment_id", paymentID, map[string]any{"status": "refunded"})
	paymentRows = nil
	selectRows(t, client, "payments", "payment_id", paymentID, &paymentRows)
	if paymentRows[0]["status"] != "refunded" {
		t.Fatalf("payment was not updated: %#v", paymentRows[0])
	}

	deleteRow(t, client, "payments", "payment_id", paymentID)
	deleteRow(t, client, "rented_properties", "rent_id", rentID)
	deleteRow(t, client, "properties", "property_id", propertyID)
	deleteRow(t, client, "travelers", "id", travelerNumericID)
	deleteRow(t, client, "managers", "manager_id", managerID)
}

func testSupabaseClient(t *testing.T) *supabase.Client {
	t.Helper()

	_ = godotenv.Load("../../.env.local")
	client, err := db.NewClient()
	if err != nil {
		t.Skipf("Supabase integration test requires valid credentials: %v", err)
	}
	return client
}

func selectRows(t *testing.T, client *supabase.Client, table, column, value string, rows *[]map[string]any) {
	t.Helper()

	_, err := client.From(table).
		Select("*", "exact", false).
		Eq(column, value).
		ExecuteTo(rows)
	if err != nil {
		t.Fatalf("select %s where %s=%q: %v", table, column, value, err)
	}
}

func insertRow(t *testing.T, client *supabase.Client, table string, row map[string]any) {
	t.Helper()

	_, _, err := client.From(table).Insert(row, false, "missing", "ignore", "never").Execute()
	if err != nil {
		if isPermissionError(err) {
			t.Skipf("Supabase integration test requires insert permission on %s: %v", table, err)
		}
		t.Fatalf("insert %s: %v", table, err)
	}
}

func updateRow(t *testing.T, client *supabase.Client, table, column, value string, row map[string]any) {
	t.Helper()

	_, _, err := client.From(table).Update(row, "", "").Eq(column, value).Execute()
	if err != nil {
		if isPermissionError(err) {
			t.Skipf("Supabase integration test requires update permission on %s: %v", table, err)
		}
		t.Fatalf("update %s where %s=%q: %v", table, column, value, err)
	}
}

func deleteRow(t *testing.T, client *supabase.Client, table, column, value string) {
	t.Helper()

	_, _, err := client.From(table).Delete("", "ignore").Eq(column, value).Execute()
	if err != nil {
		t.Fatalf("delete %s where %s=%q: %v", table, column, value, err)
	}
}

func cleanupRow(client *supabase.Client, table, column, value string) {
	_, _, _ = client.From(table).Delete("", "ignore").Eq(column, value).Execute()
}

func isPermissionError(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "row-level security") ||
		strings.Contains(message, "permission denied")
}

func rowID(t *testing.T, rows []map[string]any, table string) string {
	t.Helper()
	if len(rows) != 1 {
		t.Fatalf("expected one %s row, got %d", table, len(rows))
	}
	return fmt.Sprint(rows[0]["id"])
}
