package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/ecommerce-store/internal/models"
	"github.com/ecommerce-store/internal/repository"
)

var (
	ErrInvalidOrderRequest = errors.New("invalid order request")
	ErrProductNotFound     = errors.New("product not found")
	ErrQueueFull           = errors.New("order queue is full")
)

type OrderService struct {
	repo         *repository.Postgres
	orderChannel chan int64
}

func NewOrderService(repo *repository.Postgres, queueSize int) *OrderService {
	return &OrderService{
		repo:         repo,
		orderChannel: make(chan int64, queueSize),
	}
}

func (s *OrderService) OrderChannel() chan int64 {
	return s.orderChannel
}

func (s *OrderService) CreateOrder(ctx context.Context, customerID int64, req models.CreateOrderRequest) (*models.CreateOrderResponse, error) {
	if len(req.Items) == 0 {
		return nil, ErrInvalidOrderRequest
	}

	for _, item := range req.Items {
		if item.Quantity <= 0 {
			return nil, ErrInvalidOrderRequest
		}
		exists, err := s.repo.ProductExists(ctx, item.ProductID)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrProductNotFound
		}
	}

	order, err := s.repo.CreateOrder(ctx, customerID, req.Items)
	if err != nil {
		return nil, err
	}

	select {
	case s.orderChannel <- order.ID:
	default:
		return nil, ErrQueueFull
	}

	return &models.CreateOrderResponse{
		ID:     order.ID,
		Status: order.Status,
	}, nil
}

func (s *OrderService) GetOrder(ctx context.Context, customerID, orderID int64) (*models.Order, error) {
	order, err := s.repo.GetOrderByID(ctx, orderID, customerID)
	if err != nil {
		if errors.Is(err, repository.ErrOrderNotFound) {
			return nil, err
		}
		return nil, fmt.Errorf("get order: %w", err)
	}
	return order, nil
}

func (s *OrderService) ListOrders(ctx context.Context, customerID int64) ([]models.Order, error) {
	orders, err := s.repo.ListOrdersByCustomer(ctx, customerID)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	if orders == nil {
		orders = []models.Order{}
	}
	return orders, nil
}

func (s *OrderService) CloseQueue() {
	close(s.orderChannel)
}
