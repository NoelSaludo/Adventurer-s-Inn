package main

import (
	"context"
	"errors"
	"testing"
	"time"

	model "adventurers-inn.com/m/internal/model"
	pb "adventurers-inn.com/m/internal/proto/supabase"
	"github.com/google/uuid"
)

type fakeRepository struct {
	traveler       *model.TravelerDB
	manager        *model.ManagerDB
	err            error
	travelerStatus int32
	managerStatus  int32
	property       *model.Property
	propertyStatus int32
	gotTraveler    model.TravelerDB
	gotManager     model.ManagerDB
	gotProperty    model.Property
	gotUUID        string
}

func (f *fakeRepository) GetTraveler(string) (*model.TravelerDB, error) {
	return f.traveler, f.err
}
func (f *fakeRepository) CreateTraveler(traveler model.TravelerDB) (int32, error) {
	f.gotTraveler = traveler
	return f.travelerStatus, f.err
}
func (f *fakeRepository) UpdateTraveler(traveler model.TravelerDB) (int32, error) {
	f.gotTraveler = traveler
	return f.travelerStatus, f.err
}
func (f *fakeRepository) DeleteTraveler(uuid string) (int32, error) {
	f.gotUUID = uuid
	return f.travelerStatus, f.err
}
func (f *fakeRepository) GetManager(string) (*model.ManagerDB, error) {
	return f.manager, f.err
}
func (f *fakeRepository) CreateManager(manager model.ManagerDB) (int32, error) {
	f.gotManager = manager
	return f.managerStatus, f.err
}
func (f *fakeRepository) UpdateManager(manager model.ManagerDB) (int32, error) {
	f.gotManager = manager
	return f.managerStatus, f.err
}
func (f *fakeRepository) DeleteManager(uuid string) (int32, error) {
	f.gotUUID = uuid
	return f.managerStatus, f.err
}
func (f *fakeRepository) GetProperty(string) (*model.Property, error) {
	return f.property, f.err
}
func (f *fakeRepository) CreateProperty(property model.Property) (int32, error) {
	f.gotProperty = property
	return f.propertyStatus, f.err
}
func (f *fakeRepository) UpdateProperty(property model.Property) (int32, error) {
	f.gotProperty = property
	return f.propertyStatus, f.err
}
func (f *fakeRepository) DeleteProperty(uuid string) (int32, error) {
	f.gotUUID = uuid
	return f.propertyStatus, f.err
}

func TestGetTravelerMapsRepositoryResult(t *testing.T) {
	travelerID := uuid.New()
	createdAt := time.Date(2026, time.November, 7, 10, 20, 30, 0, time.UTC)
	traveler := &model.TravelerDB{}
	traveler.Uuid = travelerID
	traveler.FirstName = "Ada"
	traveler.LastName = "Lovelace"
	traveler.PhysicalAddress = "1 Analytical Engine Way"
	traveler.PhoneNumber = "555-0100"
	traveler.CreatedAt = createdAt
	server := NewSupabaseServer(&fakeRepository{traveler: traveler})

	got, err := server.GetTraveler(context.Background(), &pb.TravelerID{Val: travelerID.String()})

	if err != nil {
		t.Fatalf("GetTraveler returned error: %v", err)
	}
	want := &pb.GetTravelerResponse{
		Status: &pb.Status{HttpStatus: 200, HttpMessage: "Traveler retrieved successfully"},
		Traveler: &pb.Traveler{
			Uuid:            &pb.TravelerID{Val: travelerID.String()},
			FirstName:       "Ada",
			LastName:        "Lovelace",
			PhysicalAddress: "1 Analytical Engine Way",
			PhoneNumber:     "555-0100",
			CreatedAt:       createdAt.Format(time.RFC3339),
		},
	}
	if got.String() != want.String() {
		t.Fatalf("GetTraveler = %v, want %v", got, want)
	}
}

func TestGetMethodsReturnNilForMissingRecords(t *testing.T) {
	server := NewSupabaseServer(&fakeRepository{})

	traveler, travelerErr := server.GetTraveler(context.Background(), &pb.TravelerID{Val: "missing"})
	manager, managerErr := server.GetManager(context.Background(), &pb.ManagerID{Val: "missing"})

	if travelerErr != nil || managerErr != nil {
		t.Fatalf("missing records returned errors: traveler=%v manager=%v", travelerErr, managerErr)
	}
	if traveler != nil {
		t.Fatalf("missing traveler = %v; want nil", traveler)
	}
	if manager == nil || manager.GetStatus().GetHttpStatus() != 404 || manager.GetManager() != nil {
		t.Fatalf("missing manager = %v; want a 404 response without a manager", manager)
	}
}

func TestGetMethodsPropagateRepositoryErrors(t *testing.T) {
	repositoryError := errors.New("database unavailable")
	server := NewSupabaseServer(&fakeRepository{err: repositoryError})

	_, travelerErr := server.GetTraveler(context.Background(), &pb.TravelerID{Val: uuid.New().String()})
	_, managerErr := server.GetManager(context.Background(), &pb.ManagerID{Val: uuid.New().String()})

	if !errors.Is(travelerErr, repositoryError) || !errors.Is(managerErr, repositoryError) {
		t.Fatalf("errors = traveler %v, manager %v; want %v", travelerErr, managerErr, repositoryError)
	}
}

func TestCreateTravelerBuildsRecordAndValidatesStatus(t *testing.T) {
	travelerID := uuid.New()
	repository := &fakeRepository{travelerStatus: 201}
	server := NewSupabaseServer(repository)
	request := &pb.Traveler{
		Uuid:            &pb.TravelerID{Val: travelerID.String()},
		FirstName:       "Ada",
		LastName:        "Lovelace",
		PhysicalAddress: "address",
		PhoneNumber:     "phone",
	}

	got, err := server.CreateTraveler(context.Background(), request)

	if err != nil || got.GetUuid().GetVal() != travelerID.String() ||
		got.GetStatus().GetHttpStatus() != 201 {
		t.Fatalf("CreateTraveler = %v, %v; want %s, nil", got, err, travelerID)
	}
	if repository.gotTraveler.Uuid != travelerID || repository.gotTraveler.FirstName != "Ada" ||
		repository.gotTraveler.LastName != "Lovelace" || repository.gotTraveler.PhysicalAddress != "address" ||
		repository.gotTraveler.PhoneNumber != "phone" {
		t.Fatalf("repository received %+v", repository.gotTraveler)
	}

	repository.travelerStatus = 409
	if _, err := server.CreateTraveler(context.Background(), request); err == nil {
		t.Fatal("CreateTraveler returned nil error for non-201 status")
	}
}

func TestUpdateAndDeleteTravelerValidateStatusAndReturnValues(t *testing.T) {
	travelerID := uuid.New()
	repository := &fakeRepository{travelerStatus: 200}
	server := NewSupabaseServer(repository)
	request := &pb.Traveler{Uuid: &pb.TravelerID{Val: travelerID.String()}, FirstName: "Grace"}

	got, err := server.UpdateTraveler(context.Background(), request)
	if err != nil || got.GetUuid().GetVal() != travelerID.String() ||
		got.GetStatus().GetHttpStatus() != 200 {
		t.Fatalf("UpdateTraveler = %v, %v; want a successful mutation response", got, err)
	}

	got, err = server.DeleteTraveler(context.Background(), &pb.TravelerID{Val: travelerID.String()})
	if err != nil || got.GetStatus().GetHttpStatus() != 200 || repository.gotUUID != travelerID.String() {
		t.Fatalf("DeleteTraveler = %v, %v; uuid=%q", got, err, repository.gotUUID)
	}

	repository.travelerStatus = 500
	if _, err := server.UpdateTraveler(context.Background(), request); err == nil {
		t.Fatal("UpdateTraveler returned nil error for non-200 status")
	}
	if _, err := server.DeleteTraveler(context.Background(), &pb.TravelerID{Val: travelerID.String()}); err == nil {
		t.Fatal("DeleteTraveler returned nil error for non-200 status")
	}
}

func TestManagerCRUD(t *testing.T) {
	managerID := uuid.New()
	manager := &model.ManagerDB{}
	manager.Uuid = managerID
	manager.FirstName = "John"
	manager.LastName = "Smith"
	repository := &fakeRepository{
		managerStatus: 201,
		manager:       manager,
	}
	server := NewSupabaseServer(repository)
	request := &pb.Manager{Uuid: &pb.ManagerID{Val: managerID.String()}, FirstName: "Jo", LastName: "Smith"}

	got, err := server.GetManager(context.Background(), request.GetUuid())
	if err != nil || got.GetManager().GetUuid().GetVal() != managerID.String() ||
		got.GetStatus().GetHttpStatus() != 200 {
		t.Fatalf("GetManager = %v, %v", got, err)
	}
	id, err := server.CreateManager(context.Background(), request)
	if err != nil || id.GetUuid().GetVal() != managerID.String() ||
		id.GetStatus().GetHttpStatus() != 201 {
		t.Fatalf("CreateManager = %v, %v", id, err)
	}

	repository.managerStatus = 200
	id, err = server.UpdateManager(context.Background(), request)
	if err != nil || id.GetUuid().GetVal() != managerID.String() ||
		id.GetStatus().GetHttpStatus() != 200 {
		t.Fatalf("UpdateManager = %v, %v", id, err)
	}
	if _, err := server.DeleteManager(context.Background(), request.GetUuid()); err != nil {
		t.Fatalf("DeleteManager returned error: %v", err)
	}

	repository.managerStatus = 500
	if _, err := server.CreateManager(context.Background(), request); err == nil {
		t.Fatal("CreateManager returned nil error for non-201 status")
	}
	if _, err := server.UpdateManager(context.Background(), request); err == nil {
		t.Fatal("UpdateManager returned nil error for non-200 status")
	}
	if _, err := server.DeleteManager(context.Background(), request.GetUuid()); err == nil {
		t.Fatal("DeleteManager returned nil error for non-200 status")
	}
}

func TestGetPropertyMapsRepositoryResult(t *testing.T) {
	collectionID := uuid.New()
	managerID := 1
	createdAt := time.Date(2026, time.November, 7, 10, 20, 30, 0, time.UTC)
	property := &model.Property{
		ID:           1,
		PropertyID:   collectionID,
		ManagerID:    int(managerID),
		Title:        "The Prancing Pony",
		Description:  "A comfortable room",
		Address:      "1 Shire Lane",
		Rate:         125.50,
		Amenties:     []string{"Wi-Fi", "Breakfast"},
		Availability: true,
		Occupancy:    2,
		TPReference:  "TP-1",
		ImagesURL:    []string{"https://example.com/room.jpg"},
		CreatedAt:    createdAt,
	}
	server := NewSupabaseServer(&fakeRepository{property: property})

	got, err := server.GetProperty(context.Background(), &pb.PropertyID{Val: collectionID.String()})

	if err != nil {
		t.Fatalf("GetProperty returned error: %v", err)
	}
	if got.GetStatus().GetHttpStatus() != 200 || len(got.GetProperties()) != 1 {
		t.Fatalf("GetProperty response = %v; want one successful property", got)
	}
	gotProperty := got.GetProperties()[0]
	if gotProperty.GetUuid().GetVal() != collectionID.String() ||
		gotProperty.GetManagerId() != int32(managerID) ||
		gotProperty.GetTitle() != property.Title ||
		gotProperty.GetDescription() != property.Description ||
		gotProperty.GetAddress() != property.Address ||
		gotProperty.GetRate() != float32(property.Rate) ||
		gotProperty.GetAvailability() != property.Availability ||
		gotProperty.GetOccupancy() != int32(property.Occupancy) ||
		gotProperty.GetTPReference() != property.TPReference ||
		gotProperty.GetCreatedAt() != createdAt.Format(time.RFC3339) {
		t.Fatalf("GetProperty mapped property = %v", gotProperty)
	}
	if len(gotProperty.GetAmenities()) != len(property.Amenties) ||
		len(gotProperty.GetImagesURL()) != len(property.ImagesURL) {
		t.Fatalf("GetProperty mapped slices = amenities %v, images %v", gotProperty.GetAmenities(), gotProperty.GetImagesURL())
	}
}

func TestPropertyMutationsBuildRecordAndValidateStatus(t *testing.T) {
	collectionID := uuid.New()
	managerID := 1
	repository := &fakeRepository{propertyStatus: 201}
	server := NewSupabaseServer(repository)
	request := &pb.Property{
		Uuid:         &pb.PropertyID{Val: collectionID.String()},
		ManagerId:    int32(managerID),
		Title:        "The Prancing Pony",
		Description:  "A comfortable room",
		Address:      "1 Shire Lane",
		Rate:         125.5,
		Amenities:    []string{"Wi-Fi"},
		Availability: true,
		Occupancy:    2,
		TPReference:  "TP-1",
		ImagesURL:    []string{"https://example.com/room.jpg"},
	}

	got, err := server.CreateProperty(context.Background(), request)
	if err != nil || got.GetPropertyId().GetVal() != collectionID.String() ||
		got.GetStatus().GetHttpStatus() != 201 {
		t.Fatalf("CreateProperty = %v, %v", got, err)
	}
	if repository.gotProperty.PropertyID != collectionID ||
		repository.gotProperty.ManagerID != managerID ||
		repository.gotProperty.Title != request.Title ||
		repository.gotProperty.Rate != float64(request.Rate) ||
		repository.gotProperty.Occupancy != int(request.Occupancy) {
		t.Fatalf("repository received %+v", repository.gotProperty)
	}

	repository.propertyStatus = 409
	if _, err := server.CreateProperty(context.Background(), request); err == nil {
		t.Fatal("CreateProperty returned nil error for non-201 status")
	}

	repository.propertyStatus = 200
	got, err = server.UpdateProperty(context.Background(), request)
	if err != nil || got.GetPropertyId().GetVal() != collectionID.String() ||
		got.GetStatus().GetHttpStatus() != 200 {
		t.Fatalf("UpdateProperty = %v, %v", got, err)
	}
	got, err = server.DeleteProperty(context.Background(), &pb.PropertyID{Val: collectionID.String()})
	if err != nil || got.GetStatus().GetHttpStatus() != 200 || repository.gotUUID != collectionID.String() {
		t.Fatalf("DeleteProperty = %v, %v; uuid=%q", got, err, repository.gotUUID)
	}

	repository.propertyStatus = 500
	if _, err := server.UpdateProperty(context.Background(), request); err == nil {
		t.Fatal("UpdateProperty returned nil error for non-200 status")
	}
	if _, err := server.DeleteProperty(context.Background(), &pb.PropertyID{Val: collectionID.String()}); err == nil {
		t.Fatal("DeleteProperty returned nil error for non-200 status")
	}
}

func TestGetPropertyReturnsNotFoundAndPropagatesErrors(t *testing.T) {
	server := NewSupabaseServer(&fakeRepository{})
	got, err := server.GetProperty(context.Background(), &pb.PropertyID{Val: "missing"})
	if err != nil || got.GetStatus().GetHttpStatus() != 404 || len(got.GetProperties()) != 0 {
		t.Fatalf("missing property = %v, %v; want a 404 response", got, err)
	}

	repositoryError := errors.New("database unavailable")
	server = NewSupabaseServer(&fakeRepository{err: repositoryError})
	if _, err := server.GetProperty(context.Background(), &pb.PropertyID{Val: uuid.New().String()}); !errors.Is(err, repositoryError) {
		t.Fatalf("GetProperty error = %v; want %v", err, repositoryError)
	}
}
