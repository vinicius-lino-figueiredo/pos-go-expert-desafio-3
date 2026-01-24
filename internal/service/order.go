package service

import (
	"context"
	"database/sql"

	"github.com/vinicius-lino-figueiredo/pos-go-expert-desafio-3/internal/db"
	"github.com/vinicius-lino-figueiredo/pos-go-expert-desafio-3/internal/pb"
	"google.golang.org/grpc"
)

// OrderService TODO
type OrderService struct {
	pb.UnimplementedOrderServiceServer
	db *db.Queries
}

// NewOrderService TODO
func NewOrderService(c *sql.DB) *OrderService {
	return &OrderService{
		db: db.New(c),
	}
}

// CreateOrder TODO
func (s *OrderService) CreateOrder(ctx context.Context, o *pb.Order) (*pb.CreateOrderResponse, error) {
	return nil, s.db.CreateOrder(ctx, db.CreateOrderParams{
		ID:         o.Id,
		Price:      o.Price,
		Tax:        o.Tax,
		FinalPrice: o.FinalPrice,
	})
}

// ListOrder TODO
func (s *OrderService) ListOrder(_ *pb.ListOrderRequest, o grpc.ServerStreamingServer[pb.Order]) error {
	orders, err := s.db.ListOrders(o.Context())
	if err != nil {
		return err
	}
	for _, order := range orders {
		err := o.Send(&pb.Order{
			Id:         order.ID,
			Price:      order.Price,
			Tax:        order.Tax,
			FinalPrice: order.FinalPrice,
		})
		if err != nil {
			return err
		}
	}
	return nil
}
