/**
 * [Supabase Repository]
 * This file contains the implementation of the Supabase repository,
 * which interacts with the Supabase database using the supabase-go client.
 */

package main

import (
	model "adventurers-inn.com/m/internal/model"
	supabase "github.com/supabase-community/supabase-go"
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

func (r *supabaseRepository) CreateTraveler(traveler model.TravelerDB) (string, error) {
	res, _, err := r.client.From("travelers").Insert(traveler, false, "missing", "ignore", "never").Execute()
	if err != nil {
		return "", err
	}
	return string(res), nil
}

func (r *supabaseRepository) UpdateTraveler(traveler model.TravelerDB) (string, error) {
	res, _, err := r.client.From("travelers").Update(traveler, "", "").Execute()
	if err != nil {
		return "", err
	}
	return string(res), nil
}

func (r *supabaseRepository) DeleteTraveler(uuid string) (string, error) {
	res, _, err := r.client.From("travelers").Delete("", "ignore").Eq("uuid", uuid).Execute()
	if err != nil {
		return "", err
	}
	return string(res), nil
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

func (r *supabaseRepository) CreateManager(manager model.ManagerDB) (string, error) {
	res, _, err := r.client.From("managers").Insert(manager, false, "missing", "ignore", "never").Execute()
	if err != nil {
		return "", err
	}
	return string(res), nil
}

func (r *supabaseRepository) UpdateManager(manager model.ManagerDB) (string, error) {
	res, _, err := r.client.From("managers").Update(manager, "", "").Execute()
	if err != nil {
		return "", err
	}
	return string(res), nil
}

func (r *supabaseRepository) DeleteManager(uuid string) (string, error) {
	res, _, err := r.client.From("managers").Delete("", "ignore").Eq("uuid", uuid).Execute()
	if err != nil {
		return "", err
	}
	return string(res), nil
}

var _ travelerRepository = (*supabaseRepository)(nil)
