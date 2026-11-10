package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	db "adventurers-inn.com/m/internal/database"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/supabase-community/supabase-go"
)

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
