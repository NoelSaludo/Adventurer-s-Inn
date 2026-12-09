/**
 * [Supabase gRPC Server]
 * This is the main package for the Supabase gRPC server.
 * It implements the SupabaseServiceServer interface defined in the proto file
 * and provides methods to interact with the Supabase database for managing travelers and managers.
 *
 * Server settings
 * - Port : 50055
 * - Environment variables : SUPABASE_URL, SUPABASE_KEY
 */
package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	db "adventurers-inn.com/m/internal/database"
	model "adventurers-inn.com/m/internal/model"
	pb "adventurers-inn.com/m/internal/proto/supabase"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

// TODO: Allow the gateway to notify about request status from the database,
// so that the gateway can return appropriate HTTP status codes to the client.

type SupabaseServer struct {
	pb.UnimplementedSupabaseServiceServer
	repository travelerRepository
}

// travelerRepository defines the interface for interacting with the Supabase database.
type travelerRepository interface {
	GetTraveler(string) (*model.TravelerDB, error)
	CreateTraveler(model.TravelerDB) (int32, error)
	UpdateTraveler(model.TravelerDB) (int32, error)
	DeleteTraveler(string) (int32, error)

	GetManager(string) (*model.ManagerDB, error)
	CreateManager(model.ManagerDB) (int32, error)
	UpdateManager(model.ManagerDB) (int32, error)
	DeleteManager(string) (int32, error)

	GetProperty(string) (*model.Property, error)
	CreateProperty(model.Property) (int32, error)
	UpdateProperty(model.Property) (int32, error)
	DeleteProperty(string) (int32, error)

	GetRentedProperty(context.Context, string) (*model.RentedPropertyDB, error)
	ListReservationRequests(context.Context, int64) ([]model.ReservationRequestDB, error)
	CreateRentedProperty(model.RentedPropertyDB) (int32, error)
	UpdateRentedProperty(model.RentedPropertyDB) (int32, error)
	DeleteRentedProperty(string) (int32, error)

	GetPayment(string) (*model.Payment, error)
	CreatePayment(model.Payment) (int32, error)
	UpdatePayment(model.Payment) (int32, error)
	DeletePayment(string) (int32, error)
}

// NewSupabaseServer creates a new instance of SupabaseServer with the provided repository.
func NewSupabaseServer(repository travelerRepository) *SupabaseServer {
	return &SupabaseServer{repository: repository}
}

func (s *SupabaseServer) GetTraveler(ctx context.Context, req *pb.TravelerID) (
	*pb.GetTravelerResponse, error) {
	traveler, err := s.repository.GetTraveler(req.GetVal())
	if err != nil {
		return nil, err
	}

	if traveler == nil {
		return nil, nil
	}

	log.Printf("GetTraveler(%s) Called ", req.GetVal())
	return &pb.GetTravelerResponse{
		Status: &pb.Status{HttpStatus: 200, HttpMessage: "Traveler retrieved successfully"},
		Traveler: &pb.Traveler{
			Uuid:            traveler.Uuid.String(),
			FirstName:       traveler.FirstName,
			LastName:        traveler.LastName,
			PhysicalAddress: traveler.PhysicalAddress,
			PhoneNumber:     traveler.PhoneNumber,
			CreatedAt:       traveler.CreatedAt.Format(time.RFC3339),
		},
	}, nil
}

func (s *SupabaseServer) CreateTraveler(ctx context.Context, req *pb.Traveler) (
	*pb.TravelerMutationResponse, error) {
	temp := model.TravelerDB{
		Uuid:            uuid.MustParse(req.GetUuid()),
		FirstName:       req.GetFirstName(),
		LastName:        req.GetLastName(),
		PhysicalAddress: req.GetPhysicalAddress(),
		PhoneNumber:     req.GetPhoneNumber(),
		CreatedAt:       time.Now(),
	}

	res, err := s.repository.CreateTraveler(temp)
	if err != nil {
		return nil, err
	}
	if res != 201 {
		return nil, fmt.Errorf("failed to create traveler: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Traveler created successfully"}
	log.Printf("CreateTraveler(%s) Called ", req.GetUuid())
	return &pb.TravelerMutationResponse{
		Status: status,
		Uuid: &pb.TravelerID{
			Val: req.GetUuid(),
		},
	}, nil
}

func (s *SupabaseServer) UpdateTraveler(ctx context.Context, req *pb.Traveler) (
	*pb.TravelerMutationResponse, error) {
	temp := model.TravelerDB{
		Uuid:            uuid.MustParse(req.GetUuid()),
		FirstName:       req.GetFirstName(),
		LastName:        req.GetLastName(),
		PhysicalAddress: req.GetPhysicalAddress(),
		PhoneNumber:     req.GetPhoneNumber(),
		CreatedAt:       time.Now(),
	}

	res, err := s.repository.UpdateTraveler(temp)
	if err != nil {
		return nil, err
	}
	if res != 200 {
		return nil, fmt.Errorf("failed to update traveler: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Traveler updated successfully"}
	log.Printf("UpdateTraveler(%s) Called ", req.GetUuid())
	return &pb.TravelerMutationResponse{
		Status: status,
		Uuid: &pb.TravelerID{
			Val: req.GetUuid(),
		},
	}, nil
}

func (s *SupabaseServer) DeleteTraveler(ctx context.Context, req *pb.TravelerID) (
	*pb.TravelerMutationResponse, error) {
	res, err := s.repository.DeleteTraveler(req.GetVal())
	if err != nil {
		return nil, err
	}
	if res != 200 {
		return nil, fmt.Errorf("failed to delete traveler: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Traveler deleted successfully"}
	log.Printf("DeleteTraveler(%s) Called ", req.GetVal())
	return &pb.TravelerMutationResponse{Status: status}, nil
}

func (s *SupabaseServer) GetManager(ctx context.Context, req *pb.ManagerID) (
	*pb.GetManagerResponse, error) {
	manager, err := s.repository.GetManager(req.GetVal())
	if err != nil {
		return nil, err
	}

	if manager == nil {
		return &pb.GetManagerResponse{
				Status: &pb.Status{
					HttpStatus:  404,
					HttpMessage: "Manager not found",
				},
			},
			nil
	}

	log.Printf("GetManager(%s) Called ", req.GetVal())
	return &pb.GetManagerResponse{
		Status: &pb.Status{HttpStatus: 200, HttpMessage: "Manager retrieved successfully"},
		Manager: &pb.Manager{
			Uuid:      manager.Uuid.String(),
			FirstName: manager.FirstName,
			LastName:  manager.LastName,
			CreatedAt: manager.CreatedAt.Format(time.RFC3339),
		},
	}, nil
}

func (s *SupabaseServer) CreateManager(ctx context.Context, req *pb.Manager) (
	*pb.ManagerMutationResponse, error) {
	temp := model.ManagerDB{}
	temp.Uuid = uuid.MustParse(req.GetUuid())
	temp.FirstName = req.GetFirstName()
	temp.LastName = req.GetLastName()

	res, err := s.repository.CreateManager(temp)
	if err != nil {
		return nil, err
	}
	if res != 201 {
		return nil, fmt.Errorf("failed to create manager: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Manager created successfully"}
	log.Printf("CreateManager(%s) Called ", req.GetUuid())
	return &pb.ManagerMutationResponse{
		Status: status,
		Uuid: &pb.ManagerID{
			Val: temp.Uuid.String(),
		},
	}, nil
}

func (s *SupabaseServer) UpdateManager(ctx context.Context, req *pb.Manager) (
	*pb.ManagerMutationResponse, error) {
	temp := model.ManagerDB{
		Uuid:      uuid.MustParse(req.GetUuid()),
		FirstName: req.GetFirstName(),
		LastName:  req.GetLastName(),
		CreatedAt: time.Now(),
	}

	res, err := s.repository.UpdateManager(temp)
	if err != nil {
		return nil, err
	}
	if res != 200 {
		return nil, fmt.Errorf("failed to update manager: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Manager updated successfully"}
	log.Printf("UpdateManager(%s) Called ", req.GetUuid())
	return &pb.ManagerMutationResponse{
		Status: status,
		Uuid: &pb.ManagerID{
			Val: temp.Uuid.String(),
		},
	}, nil
}

func (s *SupabaseServer) DeleteManager(ctx context.Context, req *pb.ManagerID) (
	*pb.ManagerMutationResponse, error) {
	res, err := s.repository.DeleteManager(req.GetVal())
	if err != nil {
		return nil, err
	}
	if res != 200 {
		return nil, fmt.Errorf("failed to delete manager: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Manager deleted successfully"}
	log.Printf("DeleteManager(%s) Called ", req.GetVal())
	return &pb.ManagerMutationResponse{Status: status}, nil
}

func (s *SupabaseServer) GetProperty(ctx context.Context, req *pb.PropertyID) (
	*pb.GetPropertyResponse, error) {
	property, err := s.repository.GetProperty(req.GetVal())
	if err != nil {
		return nil, err
	}

	if property == nil {
		return &pb.GetPropertyResponse{
				Status: &pb.Status{
					HttpStatus:  404,
					HttpMessage: "Property not found",
				},
			},
			nil
	}

	fetched_property := &pb.Property{
		Uuid:         property.PropertyID.String(),
		ManagerId:    int32(property.ManagerID),
		Title:        property.Title,
		Description:  property.Description,
		Address:      property.Address,
		Rate:         float32(property.Rate),
		Amenities:    property.Amenties,
		Availability: property.Availability,
		Occupancy:    int32(property.Occupancy),
		TPReference:  property.TPReference,
		ImagesURL:    property.ImagesURL,
		CreatedAt:    property.CreatedAt.Format(time.RFC3339),
	}

	log.Printf("GetProperty(%s) Called ", req.GetVal())
	return &pb.GetPropertyResponse{
		Status:     &pb.Status{HttpStatus: 200, HttpMessage: "Property retrieved successfully"},
		Properties: []*pb.Property{fetched_property},
	}, nil
}

func (s *SupabaseServer) CreateProperty(ctx context.Context, req *pb.Property) (
	*pb.PropertyMutationResponse, error) {
	temp := model.Property{}
	temp.PropertyID = uuid.MustParse(req.GetUuid())
	temp.ManagerID = int(req.GetManagerId())
	temp.Title = req.GetTitle()
	temp.Description = req.GetDescription()
	temp.Address = req.GetAddress()
	temp.Rate = float64(req.GetRate())
	temp.Amenties = req.GetAmenities()
	temp.Availability = req.GetAvailability()
	temp.Occupancy = int(req.GetOccupancy())
	temp.TPReference = req.GetTPReference()
	temp.ImagesURL = req.GetImagesURL()

	res, err := s.repository.CreateProperty(temp)
	if err != nil {
		return nil, err
	}
	if res != 201 {
		return nil, fmt.Errorf("failed to create property: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Property created successfully"}
	log.Printf("CreateProperty(%s) Called ", req.GetUuid())
	return &pb.PropertyMutationResponse{
		Status: status,
		PropertyId: &pb.PropertyID{
			Val: temp.PropertyID.String(),
		},
	}, nil
}

func (s *SupabaseServer) UpdateProperty(ctx context.Context, req *pb.Property) (
	*pb.PropertyMutationResponse, error) {
	temp := model.Property{}
	temp.PropertyID = uuid.MustParse(req.GetUuid())
	temp.ManagerID = int(req.GetManagerId())
	temp.Title = req.GetTitle()
	temp.Description = req.GetDescription()
	temp.Address = req.GetAddress()
	temp.Rate = float64(req.GetRate())
	temp.Amenties = req.GetAmenities()
	temp.Availability = req.GetAvailability()
	temp.Occupancy = int(req.GetOccupancy())
	temp.TPReference = req.GetTPReference()
	temp.ImagesURL = req.GetImagesURL()

	res, err := s.repository.UpdateProperty(temp)
	if err != nil {
		return nil, err
	}
	if res != 200 {
		return nil, fmt.Errorf("failed to update property: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Property updated successfully"}
	log.Printf("UpdateProperty(%s) Called ", req.GetUuid())
	return &pb.PropertyMutationResponse{
		Status: status,
		PropertyId: &pb.PropertyID{
			Val: temp.PropertyID.String(),
		},
	}, nil
}

func (s *SupabaseServer) DeleteProperty(ctx context.Context, req *pb.PropertyID) (
	*pb.PropertyMutationResponse, error) {
	res, err := s.repository.DeleteProperty(req.GetVal())
	if err != nil {
		return nil, err
	}
	if res != 200 {
		return nil, fmt.Errorf("failed to delete property: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Property deleted successfully"}
	log.Printf("DeleteProperty(%s) Called ", req.GetVal())
	return &pb.PropertyMutationResponse{Status: status}, nil
}

func (s *SupabaseServer) GetRentedProp(ctx context.Context, req *pb.RentedPropID) (
	*pb.GetRentedPropResponse, error) {
	rentedProperty, err := s.repository.GetRentedProperty(ctx, req.GetVal())
	if err != nil {
		return nil, err
	}
	if rentedProperty == nil {
		return &pb.GetRentedPropResponse{
			Status: &pb.Status{HttpStatus: 404, HttpMessage: "Rented property not found"},
		}, nil
	}

	return &pb.GetRentedPropResponse{
		Status: &pb.Status{HttpStatus: 200, HttpMessage: "Rented property retrieved successfully"},
		RentedProps: []*pb.RentedProp{
			{
				Uuid:       rentedProperty.RentId.String(),
				PropertyID: int32(rentedProperty.PropertyId),
				TravelerID: int32(rentedProperty.TravelerId),
				RentedAt:   rentedProperty.RentedAt.Format(time.RFC3339),
				CheckInAt:  rentedProperty.CheckinAt.Format(time.RFC3339),
				CheckOutAt: rentedProperty.CheckoutAt.Format(time.RFC3339),
				CreatedAt:  rentedProperty.CreatedAt.Format(time.RFC3339),
				DatabaseId: rentedProperty.Id,
			}},
	}, nil
}

func (s *SupabaseServer) GetReservationRequests(ctx context.Context, req *pb.ReservationRequestsQuery) (
	*pb.GetReservationRequestsResponse, error) {
	reservationID := req.GetReservationId()
	if reservationID <= 0 {
		return &pb.GetReservationRequestsResponse{
			Status: &pb.Status{HttpStatus: 400, HttpMessage: "reservation_id must be positive"},
		}, nil
	}

	requests, err := s.repository.ListReservationRequests(ctx, reservationID)
	if err != nil {
		return nil, err
	}

	response := &pb.GetReservationRequestsResponse{
		Status:   &pb.Status{HttpStatus: 200, HttpMessage: "Reservation requests retrieved successfully"},
		Requests: make([]*pb.ReservationRequest, 0, len(requests)),
	}
	for _, request := range requests {
		response.Requests = append(response.Requests, &pb.ReservationRequest{
			Id:                request.ID,
			ReservationId:     request.ReservationID,
			Source:            request.Source,
			ExternalRequestId: request.ExternalRequestID,
			RequestText:       request.RequestText,
			CreatedAt:         request.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	return response, nil
}

func (s *SupabaseServer) CreateRentedProperty(ctx context.Context, req *pb.RentedProp) (
	*pb.RentedPropMutationResponse, error) {
	temp := model.RentedPropertyDB{
		RentId:     uuid.MustParse(req.GetUuid()),
		PropertyId: int(req.GetPropertyID()),
		TravelerId: int(req.GetTravelerID()),
		RentedAt:   time.Now(),
		CheckinAt:  time.Now(),
		CheckoutAt: time.Now().Add(24 * time.Hour),
		CreatedAt:  time.Now(),
	}

	res, err := s.repository.CreateRentedProperty(temp)
	if err != nil {
		return nil, err
	}
	if res != 201 {
		return nil, fmt.Errorf("failed to create rented property: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Rented property created successfully"}
	log.Printf("CreateRentedProperty(%s) Called ", req.GetUuid())
	return &pb.RentedPropMutationResponse{
		Status: status,
		RentedPropID: &pb.RentedPropID{
			Val: temp.RentId.String(),
		},
	}, nil
}

func (s *SupabaseServer) UpdateRentedProperty(ctx context.Context, req *pb.RentedProp) (
	*pb.RentedPropMutationResponse, error) {
	temp := model.RentedPropertyDB{
		RentId:     uuid.MustParse(req.GetUuid()),
		PropertyId: int(req.GetPropertyID()),
		TravelerId: int(req.GetTravelerID()),
		RentedAt:   time.Now(),
		CheckinAt:  time.Now(),
		CheckoutAt: time.Now().Add(24 * time.Hour),
		CreatedAt:  time.Now(),
	}

	res, err := s.repository.UpdateRentedProperty(temp)
	if err != nil {
		return nil, err
	}
	if res != 200 {
		return nil, fmt.Errorf("failed to update rented property: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Rented property updated successfully"}
	log.Printf("UpdateRentedProperty(%s) Called ", req.GetUuid())
	return &pb.RentedPropMutationResponse{
		Status: status,
		RentedPropID: &pb.RentedPropID{
			Val: temp.RentId.String(),
		},
	}, nil
}

func (s *SupabaseServer) DeleteRentedProperty(ctx context.Context, req *pb.RentedPropID) (
	*pb.RentedPropMutationResponse, error) {
	res, err := s.repository.DeleteRentedProperty(req.GetVal())
	if err != nil {
		return nil, err
	}
	if res != 200 {
		return nil, fmt.Errorf("failed to delete rented property: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Rented property deleted successfully"}
	log.Printf("DeleteRentedProperty(%s) Called ", req.GetVal())
	return &pb.RentedPropMutationResponse{
		Status: status,
	}, nil
}

func (s *SupabaseServer) GetPayment(ctx context.Context, req *pb.PaymentID) (
	*pb.GetPaymentResponse, error) {
	payment, err := s.repository.GetPayment(req.GetVal())
	if err != nil {
		return nil, err
	}
	if payment == nil {
		return nil, fmt.Errorf("payment not found")
	}

	return &pb.GetPaymentResponse{
		Status: &pb.Status{HttpStatus: 200, HttpMessage: "Payment retrieved successfully"},
		Payment: &pb.Payment{
			Uuid:            payment.Uuid.String(),
			RentedID:        int32(payment.RentedID),
			PaymentProvider: payment.PaymentProvider,
			PaymentMethod:   payment.PaymentMethod,
			Amount:          float32(payment.Amount),
			Discount:        float32(payment.Discount),
			Status:          payment.Status,
			UpdatedAt:       payment.UpdatedAt.Format(time.RFC3339),
			CreatedAt:       payment.CreatedAt.Format(time.RFC3339),
		},
	}, nil
}

func (s *SupabaseServer) CreatePayment(ctx context.Context, req *pb.Payment) (
	*pb.PaymentMutationResponse, error) {
	temp := model.Payment{
		Uuid:            uuid.MustParse(req.GetUuid()),
		RentedID:        int(req.GetRentedID()),
		PaymentProvider: req.GetPaymentProvider(),
		PaymentMethod:   req.GetPaymentMethod(),
		Amount:          float64(req.GetAmount()),
		Discount:        float64(req.GetDiscount()),
		Status:          req.GetStatus(),
		UpdatedAt:       time.Now(),
		CreatedAt:       time.Now(),
	}

	res, err := s.repository.CreatePayment(temp)
	if err != nil {
		return nil, err
	}
	if res != 201 {
		return nil, fmt.Errorf("failed to create payment: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Payment created successfully"}
	log.Printf("CreatePayment(%s) Called ", req.GetUuid())
	return &pb.PaymentMutationResponse{
		Status: status,
		PaymentID: &pb.PaymentID{
			Val: temp.Uuid.String(),
		},
	}, nil
}

func (s *SupabaseServer) UpdatePayment(ctx context.Context, req *pb.Payment) (
	*pb.PaymentMutationResponse, error) {
	temp := model.Payment{
		Uuid:            uuid.MustParse(req.GetUuid()),
		RentedID:        int(req.GetRentedID()),
		PaymentProvider: req.GetPaymentProvider(),
		PaymentMethod:   req.GetPaymentMethod(),
		Amount:          float64(req.GetAmount()),
		Discount:        float64(req.GetDiscount()),
		Status:          req.GetStatus(),
		UpdatedAt:       time.Now(),
		CreatedAt:       time.Now(),
	}

	res, err := s.repository.UpdatePayment(temp)
	if err != nil {
		return nil, err
	}
	if res != 200 {
		return nil, fmt.Errorf("failed to update payment: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Payment updated successfully"}
	log.Printf("UpdatePayment(%s) Called ", req.GetUuid())
	return &pb.PaymentMutationResponse{
		Status: status,
		PaymentID: &pb.PaymentID{
			Val: temp.Uuid.String(),
		},
	}, nil
}

func (s *SupabaseServer) DeletePayment(ctx context.Context, req *pb.PaymentID) (
	*pb.PaymentMutationResponse, error) {
	res, err := s.repository.DeletePayment(req.GetVal())
	if err != nil {
		return nil, err
	}
	if res != 200 {
		return nil, fmt.Errorf("failed to delete payment: %d", res)
	}

	status := &pb.Status{HttpStatus: res, HttpMessage: "Payment deleted successfully"}
	log.Printf("DeletePayment(%s) Called ", req.GetVal())
	return &pb.PaymentMutationResponse{
		Status: status,
	}, nil
}

func main() {
	log.New(os.Stdout, "[Supabase gRPC Server] ", log.LstdFlags|log.Lshortfile)

	err := godotenv.Load(".env.local")

	lis, err := net.Listen("tcp", ":50055")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	var opts []grpc.ServerOption
	srv := grpc.NewServer(opts...)
	client, err := db.NewClient()
	if err != nil {
		log.Fatalf("supabase client: %v", err)
	}
	pb.RegisterSupabaseServiceServer(
		srv,
		NewSupabaseServer(newSupabaseRepository(
			client,
			os.Getenv("SUPABASE_URL"),
			os.Getenv("SUPABASE_KEY"),
		)),
	)
	log.Fatal(srv.Serve(lis))

	log.Printf("Supabase gRPC server is running on port 50055")
}
