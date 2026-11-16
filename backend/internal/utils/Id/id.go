package id

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ValidateID(id string) error {
	if id == "" {
		return status.Error(codes.InvalidArgument, "reservation id is required")
	}
	if _, err := parseUUID(id); err != nil {
		return status.Error(codes.InvalidArgument, "reservation id must be a UUID")
	}
	return nil
}

func parseUUID(id string) (string, error) {
	if len(id) != 36 {
		return "", errors.New("invalid UUID")
	}
	for i, char := range id {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if char != '-' {
				return "", errors.New("invalid UUID")
			}
			continue
		}
		if (char < '0' || char > '9') && (char < 'a' || char > 'f') && (char < 'A' || char > 'F') {
			return "", errors.New("invalid UUID")
		}
	}
	return id, nil
}
