package main

import (
	paymentpb "adventurers-inn.com/m/internal/proto/payment"
	supabasepb "adventurers-inn.com/m/internal/proto/supabase"
	id "adventurers-inn.com/m/internal/utils/Id"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func paymentFromSave(req *paymentpb.SavePaymentRequest) (*paymentpb.Payment, error) {
	if err := validatePayment(req.GetId(), req.GetRentedId(), req.GetPaymentProvider(), req.GetPaymentMethod(), req.GetAmount()); err != nil {
		return nil, err
	}
	return &paymentpb.Payment{
		Id:              req.GetId(),
		RentedId:        req.GetRentedId(),
		PaymentProvider: req.GetPaymentProvider(),
		PaymentMethod:   req.GetPaymentMethod(),
		Amount:          req.GetAmount(),
		Discount:        req.GetDiscount(),
		Status:          req.GetStatus(),
	}, nil
}

func paymentFromUpdate(req *paymentpb.UpdatePaymentRequest) (*paymentpb.Payment, error) {
	if err := validatePayment(req.GetId(), req.GetRentedId(), req.GetPaymentProvider(), req.GetPaymentMethod(), req.GetAmount()); err != nil {
		return nil, err
	}
	return &paymentpb.Payment{
		Id:              req.GetId(),
		RentedId:        req.GetRentedId(),
		PaymentProvider: req.GetPaymentProvider(),
		PaymentMethod:   req.GetPaymentMethod(),
		Amount:          req.GetAmount(),
		Discount:        req.GetDiscount(),
		Status:          req.GetStatus(),
	}, nil
}

func validatePayment(paymentID string, rentedID int32, provider, method string, amount float32) error {
	if err := id.ValidateID(paymentID); err != nil {
		return status.Error(codes.InvalidArgument, "payment id must be a UUID")
	}
	if rentedID <= 0 {
		return status.Error(codes.InvalidArgument, "rented_id is required")
	}
	if provider == "" {
		return status.Error(codes.InvalidArgument, "payment_provider is required")
	}
	if method == "" {
		return status.Error(codes.InvalidArgument, "payment_method is required")
	}
	if amount < 0 {
		return status.Error(codes.InvalidArgument, "amount must not be negative")
	}
	return nil
}

func toSupabasePayment(payment *paymentpb.Payment) *supabasepb.Payment {
	return &supabasepb.Payment{
		Uuid:            payment.GetId(),
		RentedID:        payment.GetRentedId(),
		PaymentProvider: payment.GetPaymentProvider(),
		PaymentMethod:   payment.GetPaymentMethod(),
		Amount:          payment.GetAmount(),
		Discount:        payment.GetDiscount(),
		Status:          payment.GetStatus(),
	}
}

func requireStatus(response *supabasepb.Status, expected int32, operation string) error {
	if response == nil {
		return status.Errorf(codes.Unavailable, "supabase returned no status for %s", operation)
	}
	if response.GetHttpStatus() != expected {
		return status.Errorf(codes.FailedPrecondition, "supabase failed to %s: %d", operation, response.GetHttpStatus())
	}
	return nil
}

func downstreamError(err error) error {
	return status.Errorf(codes.Unavailable, "supabase payment request failed: %v", err)
}
