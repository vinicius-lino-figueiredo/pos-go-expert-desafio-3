package service

import (
	"context"

	"github.com/vinicius-lino-figueiredo/pos-go-expert-desafio-3/internal/db"
	"github.com/vinicius-lino-figueiredo/pos-go-expert-desafio-3/internal/pb"
	"google.golang.org/grpc"
)

// OrderService TODO
type OrderService struct {
	pb.UnimplementedOrderServiceServer
	q *db.Queries
}

// NewOrderService TODO
func NewOrderService(q *db.Queries) *OrderService {
	return &OrderService{
		q: q,
	}
}

// CreateOrder TODO
func (s *OrderService) CreateOrder(ctx context.Context, o *pb.Order) (*pb.Order, error) {
	order, err := s.q.CreateOrder(ctx, db.CreateOrderParams{
		ID:         o.Id,
		Price:      o.Price,
		Tax:        o.Tax,
		FinalPrice: o.FinalPrice,
	})
	if err != nil {
		return nil, err
	}
	return &pb.Order{
		Id:         order.ID,
		Price:      order.Price,
		Tax:        order.Tax,
		FinalPrice: o.FinalPrice,
	}, nil
}

// ListOrder TODO
func (s *OrderService) ListOrder(_ *pb.ListOrderRequest, o grpc.ServerStreamingServer[pb.Order]) error {
	orders, err := s.q.ListOrders(o.Context())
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
