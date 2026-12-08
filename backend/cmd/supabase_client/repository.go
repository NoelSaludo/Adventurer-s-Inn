/**
 * [Supabase Repository]
 * This file contains the implementation of the Supabase repository,
 * which interacts with the Supabase database using the supabase-go client.
 */

package main

import (
	model "adventurers-inn.com/m/internal/model"
	supabase "github.com/supabase-community/supabase-go"
	"strconv"
)

type supabaseRepository struct {
	client *supabase.Client
}

// newSupabaseRepository creates a new instance of supabaseRepository with the provided Supabase client.
func newSupabaseRepository(client *supabase.Client) *supabaseRepository {
	return &supabaseRepository{client: client}
}

func (r *supabaseRepository) GetTraveler(uuid string) (*model.TravelerDB, error) {
	travelers := []*model.TravelerDB{}
	_, err := r.client.From("travelers").Select("*", "exact", false).Eq("uuid", uuid).ExecuteTo(&travelers)
	if err != nil {
		return nil, err
	}
	if len(travelers) == 0 {
		return nil, nil
	}
	return travelers[0], nil
}

func (r *supabaseRepository) CreateTraveler(traveler model.TravelerDB) (int32, error) {
	_, _, err := r.client.From("travelers").Insert(traveler, false, "missing", "ignore", "never").Execute()
	if err != nil {
		return 0, err
	}
	return 201, nil
}

func (r *supabaseRepository) UpdateTraveler(traveler model.TravelerDB) (int32, error) {
	_, _, err := r.client.From("travelers").Update(traveler, "", "").Execute()
	if err != nil {
		return 0, err
	}
	return 200, nil
}

func (r *supabaseRepository) DeleteTraveler(uuid string) (int32, error) {
	_, _, err := r.client.From("travelers").Delete("", "ignore").Eq("uuid", uuid).Execute()
	if err != nil {
		return 0, err
	}
	return 200, nil
}

func (r *supabaseRepository) GetManager(uuid string) (*model.ManagerDB, error) {
	managers := []*model.ManagerDB{}
	_, err := r.client.From("managers").Select("*", "missing", false).Eq("uuid", uuid).ExecuteTo(&managers)
	if err != nil {
		return nil, err
	}
	if len(managers) == 0 {
		return nil, nil
	}
	return managers[0], nil
}

func (r *supabaseRepository) CreateManager(manager model.ManagerDB) (int32, error) {
	_, _, err := r.client.From("managers").Insert(manager, false, "missing", "ignore", "never").Execute()
	if err != nil {
		return 0, err
	}
	return 201, nil
}

func (r *supabaseRepository) UpdateManager(manager model.ManagerDB) (int32, error) {
	_, _, err := r.client.From("managers").Update(manager, "", "").Execute()
	if err != nil {
		return 0, err
	}
	return 200, nil
}

func (r *supabaseRepository) DeleteManager(uuid string) (int32, error) {
	_, _, err := r.client.From("managers").Delete("", "ignore").Eq("uuid", uuid).Execute()
	if err != nil {
		return 0, err
	}
	return 200, nil
}

func (r *supabaseRepository) GetProperty(uuid string) (*model.Property, error) {
	properties := []*model.Property{}
	_, err := r.client.From("properties").Select("*", "missing", false).Eq("property_id", uuid).ExecuteTo(&properties)
	if err != nil {
		return nil, err
	}
	if len(properties) == 0 {
		return nil, nil
	}
	return properties[0], nil
}

func (r *supabaseRepository) CreateProperty(property model.Property) (int32, error) {
	_, _, err := r.client.From("properties").Insert(property, false, "missing", "ignore", "never").Execute()
	if err != nil {
		return 0, err
	}
	return 201, nil
}

func (r *supabaseRepository) UpdateProperty(property model.Property) (int32, error) {
	_, _, err := r.client.From("properties").Update(property, "", "").Eq("property_id", property.PropertyID.String()).Execute()
	if err != nil {
		return 0, err
	}
	return 200, nil
}

func (r *supabaseRepository) DeleteProperty(uuid string) (int32, error) {
	_, _, err := r.client.From("properties").Delete("", "ignore").Eq("property_id", uuid).Execute()
	if err != nil {
		return 0, err
	}
	return 200, nil
}

func (r *supabaseRepository) GetRentedProperty(uuid string) (*model.RentedPropertyDB, error) {
	rentedProperties := []*model.RentedPropertyDB{}
	_, err := r.client.From("rented_properties").Select("*", "missing", false).Eq("rent_id", uuid).ExecuteTo(&rentedProperties)
	if err != nil {
		return nil, err
	}
	if len(rentedProperties) == 0 {
		return nil, nil
	}
	return rentedProperties[0], nil
}

func (r *supabaseRepository) ListReservationRequests(reservationID int64) ([]model.ReservationRequestDB, error) {
	requests := []model.ReservationRequestDB{}
	_, err := r.client.From("reservation_requests").
		Select("id,reservation_id,source,external_request_id,request_text,created_at", "", false).
		Eq("reservation_id", strconv.FormatInt(reservationID, 10)).
		ExecuteTo(&requests)
	if err != nil {
		return nil, err
	}
	return requests, nil
}

func (r *supabaseRepository) CreateRentedProperty(rentedProperty model.RentedPropertyDB) (int32, error) {
	_, _, err := r.client.From("rented_properties").Insert(rentedProperty, false, "missing", "ignore", "never").Execute()
	if err != nil {
		return 0, err
	}
	return 201, nil
}

func (r *supabaseRepository) UpdateRentedProperty(rentedProperty model.RentedPropertyDB) (int32, error) {
	_, _, err := r.client.From("rented_properties").Update(rentedProperty, "", "").Execute()
	if err != nil {
		return 0, err
	}
	return 200, nil
}

func (r *supabaseRepository) DeleteRentedProperty(uuid string) (int32, error) {
	_, _, err := r.client.From("rented_properties").Delete("", "ignore").Eq("rent_id", uuid).Execute()
	if err != nil {
		return 0, err
	}
	return 200, nil
}

func (r *supabaseRepository) GetPayment(uuid string) (*model.Payment, error) {
	payments := []*model.Payment{}
	_, err := r.client.From("payments").Select("*", "missing", false).Eq("payment_id", uuid).ExecuteTo(&payments)
	if err != nil {
		return nil, err
	}
	if len(payments) == 0 {
		return nil, nil
	}
	return payments[0], nil
}

func (r *supabaseRepository) CreatePayment(payment model.Payment) (int32, error) {
	_, _, err := r.client.From("payments").Insert(payment, false, "missing", "ignore", "never").Execute()
	if err != nil {
		return 0, err
	}
	return 201, nil
}

func (r *supabaseRepository) UpdatePayment(payment model.Payment) (int32, error) {
	_, _, err := r.client.From("payments").Update(payment, "", "").Eq("payment_id", payment.Uuid.String()).Execute()
	if err != nil {
		return 0, err
	}
	return 200, nil
}

func (r *supabaseRepository) DeletePayment(uuid string) (int32, error) {
	_, _, err := r.client.From("payments").Delete("", "ignore").Eq("payment_id", uuid).Execute()
	if err != nil {
		return 0, err
	}
	return 200, nil
}

var _ travelerRepository = (*supabaseRepository)(nil)
