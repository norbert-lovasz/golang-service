package grpc

import (
	"context"
	"time"

	api "inventory/api"
	"inventory/internal/inventory"
)

type Server struct {
	api.UnimplementedInventoryServer
	store *inventory.Store
}

func NewServer(store *inventory.Store) *Server {
	return &Server{store: store}
}

func (s *Server) Reserve(ctx context.Context, in *api.ReserveRequest) (*api.ReserveResponse, error) {
	res, err := s.store.Reserve(in.GetSku(), int(in.GetQty()), time.Duration(in.GetTtlSeconds())*time.Second)
	if err != nil {
		return nil, err
	}
	return &api.ReserveResponse{
		ReservationId: res.ID,
		Status:        string(res.Status),
		ExpiresAt:     res.ExpiresAt.Format(time.RFC3339),
	}, nil
}

func (s *Server) Allocate(ctx context.Context, in *api.AllocateRequest) (*api.StatusResponse, error) {
	res, err := s.store.Allocate(in.GetReservationId())
	if err != nil {
		return nil, err
	}
	return &api.StatusResponse{Status: string(res.Status)}, nil
}

func (s *Server) Release(ctx context.Context, in *api.ReleaseRequest) (*api.StatusResponse, error) {
	res, err := s.store.Release(in.GetReservationId())
	if err != nil {
		return nil, err
	}
	return &api.StatusResponse{Status: string(res.Status)}, nil
}

func (s *Server) GetStock(ctx context.Context, in *api.StockRequest) (*api.StockResponse, error) {
	st := s.store.GetStock(in.GetSku())
	return &api.StockResponse{
		Sku:       st.SKU,
		Available: int32(st.Available),
		Reserved:  int32(st.Reserved),
		Allocated: int32(st.Allocated),
	}, nil
}
