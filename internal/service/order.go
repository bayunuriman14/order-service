package service

import (
	"context"
	"errors"

	"github.com/bayunuriman14/order-service/internal/model"
	"github.com/bayunuriman14/order-service/internal/repository"
	"github.com/google/uuid"
)

type OrderService struct {
	orders *repository.OrderRepository
}

func NewOrderService(orders *repository.OrderRepository) *OrderService {
	return &OrderService{orders: orders}
}

func (s *OrderService) PlaceOrder(ctx context.Context, productID uuid.UUID, quantity int64) (*model.Order, error) {
	o, err := s.orders.CreateOrder(ctx, productID, quantity)
	if err != nil {
		if errors.Is(err, repository.ErrOutOfStock) || errors.Is(err, repository.ErrProductNotFound) {
			return nil, err
		}
		return nil, err
	}
	return o, nil
}

func (s *OrderService) GetOrder(ctx context.Context, id uuid.UUID) (*model.Order, error) {
	return s.orders.GetByID(ctx, id)
}
