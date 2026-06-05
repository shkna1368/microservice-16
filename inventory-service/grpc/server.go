package grpc

import (
	"context"

	"google.golang.org/grpc"
)

type InventoryServer struct {
	UnimplementedInventoryServiceServer
}

type UnimplementedInventoryServiceServer struct{}

type ReserveStockRequest struct {
	ProductID string
	Quantity  int32
}

type ReserveStockResponse struct {
	Success bool
}

type CheckStockRequest struct {
	ProductID string
}

type CheckStockResponse struct {
	Available int32
}

func (s *InventoryServer) ReserveStock(ctx context.Context, req *ReserveStockRequest) (*ReserveStockResponse, error) {
	return &ReserveStockResponse{Success: true}, nil
}

func (s *InventoryServer) CheckStock(ctx context.Context, req *CheckStockRequest) (*CheckStockResponse, error) {
	return &CheckStockResponse{Available: 100}, nil
}

func Register(s *grpc.Server) {
	// In production, register generated proto service here
	_ = &InventoryServer{}
}
