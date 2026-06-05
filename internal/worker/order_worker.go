package worker

import (
	"context"
	"log"
	"time"

	"github.com/ecommerce-store/internal/models"
	"github.com/ecommerce-store/internal/repository"
)

type OrderWorker struct {
	repo         *repository.Postgres
	orderChannel <-chan int64
}

func NewOrderWorker(repo *repository.Postgres, orderChannel <-chan int64) *OrderWorker {
	return &OrderWorker{
		repo:         repo,
		orderChannel: orderChannel,
	}
}

func (w *OrderWorker) Start(ctx context.Context, workerCount int) {
	for i := 0; i < workerCount; i++ {
		go w.processOrders(ctx, i+1)
	}
}

func (w *OrderWorker) processOrders(ctx context.Context, workerID int) {
	log.Printf("worker %d started", workerID)
	for {
		select {
		case <-ctx.Done():
			log.Printf("worker %d stopping", workerID)
			return
		case orderID, ok := <-w.orderChannel:
			if !ok {
				log.Printf("worker %d: channel closed", workerID)
				return
			}
			w.processOrder(ctx, orderID, workerID)
		}
	}
}

func (w *OrderWorker) processOrder(ctx context.Context, orderID int64, workerID int) {
	log.Printf("worker %d processing order %d", workerID, orderID)
	time.Sleep(3 * time.Second)

	if err := w.repo.UpdateOrderStatus(ctx, orderID, models.OrderStatusCompleted); err != nil {
		log.Printf("worker %d failed to complete order %d: %v", workerID, orderID, err)
		return
	}
	log.Printf("worker %d completed order %d", workerID, orderID)
}
