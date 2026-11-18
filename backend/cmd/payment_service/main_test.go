package main

import (
	"testing"

	paymentpb "adventurers-inn.com/m/internal/proto/payment"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestPaymentFromSave(t *testing.T) {
	req := &paymentpb.SavePaymentRequest{
		Id:              "123e4567-e89b-12d3-a456-426614174000",
		RentedId:        42,
		PaymentProvider: "Third Party",
		PaymentMethod:   "Card",
		Amount:          125.5,
		Discount:        10,
		Status:          "paid",
	}

	payment, err := paymentFromSave(req)
	if err != nil {
		t.Fatalf("paymentFromSave() error = %v", err)
	}
	if payment.GetRentedId() != req.GetRentedId() || payment.GetStatus() != req.GetStatus() {
		t.Fatalf("payment data was not preserved: %#v", payment)
	}
}

func TestPaymentFromUpdateRejectsMalformedID(t *testing.T) {
	_, err := paymentFromUpdate(&paymentpb.UpdatePaymentRequest{
		Id:              "not-a-uuid",
		RentedId:        42,
		PaymentProvider: "Third Party",
		PaymentMethod:   "Card",
		Amount:          125.5,
		Status:          "refunded",
	})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("status.Code() = %v, want %v", status.Code(err), codes.InvalidArgument)
	}
}
