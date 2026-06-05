package grpc_clients

import (
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	InventoryClient *grpc.ClientConn
	ShippingClient  *grpc.ClientConn
)

func Init() {
	var err error
	InventoryClient, err = grpc.NewClient("inventory-service:50052", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("failed to connect inventory grpc: %v", err)
	}
	ShippingClient, err = grpc.NewClient("shipping-service:50053", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("failed to connect shipping grpc: %v", err)
	}
}
