package main

import (
	"log"
	"net"

	grpc "google.golang.org/grpc"

	api "inventory/api"
	"inventory/internal/inventory"
	telemetry "inventory/internal/telemetry"
	grpcsrv "inventory/internal/transport/grpc"
)

func main() {
	telemetry.Init()

	lis, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	s := grpc.NewServer()
	store := inventory.NewStore(inventory.WithDefaultStock(1000))
	api.RegisterInventoryServer(s, grpcsrv.NewServer(store))

	log.Println("gRPC listening on :9090")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
