package grpc

import (
	"context"

	"google.golang.org/grpc"
)

type ShippingServer struct {
	UnimplementedShippingServiceServer
}

type UnimplementedShippingServiceServer struct{}

type CreateShipmentRequest struct {
	OrderID string
	Address string
}

type CreateShipmentResponse struct {
	TrackingID string
}

func (s *ShippingServer) CreateShipment(ctx context.Context, req *CreateShipmentRequest) (*CreateShipmentResponse, error) {
	return &CreateShipmentResponse{TrackingID: "TRACK-001"}, nil
}

func Register(s *grpc.Server) {
	_ = &ShippingServer{}
}
