package main

import (
	"log"
	"net"

	"inventory-service/db"
	grpcserver "inventory-service/grpc"
	"inventory-service/handlers"
	"inventory-service/logger"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

func main() {
	l := logger.New()
	defer l.Close()

	db.InitPostgres()

	go func() {
		lis, err := net.Listen("tcp", ":50052")
		if err != nil {
			log.Fatalf("failed to listen grpc: %v", err)
		}
		s := grpc.NewServer()
		grpcserver.Register(s)
		l.Log("gRPC server on :50052")
		if err := s.Serve(lis); err != nil {
			log.Fatalf("grpc serve: %v", err)
		}
	}()

	r := gin.Default()
	r.Use(func(c *gin.Context) {
		l.Log(c.Request.Method + " " + c.Request.URL.Path)
		c.Next()
	})
	r.GET("/inventory", handlers.GetInventory)
	r.POST("/inventory", handlers.PostInventory)

	log.Fatal(r.Run(":8005"))
}
