// Package v1 provides gRPC handlers for the Driver Service.
package v1

import (
	"context"

	pb "github.com/hodeifa/hyperlocal-backend/proto/driver/v1"
)

// DriverGRPCHandler handles gRPC requests for driver operations.
type DriverGRPCHandler struct {
	pb.UnimplementedDriverServiceServer
}

// NewDriverGRPCHandler creates a new DriverGRPCHandler instance.
func NewDriverGRPCHandler() *DriverGRPCHandler {
	return &DriverGRPCHandler{}
}

// CheckPhoneExists checks if a phone number is already registered as a driver.
// Used for dual-role detection during customer registration.
func (h *DriverGRPCHandler) CheckPhoneExists(ctx context.Context, req *pb.CheckPhoneExistsRequest) (*pb.CheckPhoneExistsResponse, error) {
	// STUB: Sementara return false.
	// Nanti di Sprint 5 akan diisi query ke DB: SELECT EXISTS(SELECT 1 FROM drivers WHERE phone_number = $1 AND is_active = TRUE)
	return &pb.CheckPhoneExistsResponse{
		Exists: false,
	}, nil
}
