package main

import (
	"log"
	"net"

	"shipping-service/db"
	grpcserver "shipping-service/grpc"
	"shipping-service/handlers"
	"shipping-service/logger"

	"github.com/labstack/echo/v5"
	"google.golang.org/grpc"
)

func main() {
	l := logger.New()
	defer l.Close()

	db.InitMySQL()

	go func() {
		lis, err := net.Listen("tcp", ":50053")
		if err != nil {
			log.Fatalf("failed to listen grpc: %v", err)
		}
		s := grpc.NewServer()
		grpcserver.Register(s)
		l.Log("gRPC server on :50053")
		if err := s.Serve(lis); err != nil {
			log.Fatalf("grpc serve: %v", err)
		}
	}()

	e := echo.New()
	e.GET("/shipments", handlers.GetShipments)
	e.POST("/shipments", handlers.PostShipment)

	log.Fatal(e.Start(":8007"))
}
