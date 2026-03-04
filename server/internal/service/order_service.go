package service

import (
	"context"
	"errors"
	"time"

	openapi "github.com/GIT_USER_ID/GIT_REPO_ID/go"
	"github.com/GIT_USER_ID/GIT_REPO_ID/internal/repository"
	"github.com/google/uuid"
)

type OrderService struct {
	orderRepo   *repository.OrderRepo
	productRepo *repository.ProductRepo
	limitMin    int
}

func NewOrderService(orderRepo *repository.OrderRepo, productRepo *repository.ProductRepo, limitMin int) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		productRepo: productRepo,
		limitMin:    limitMin,
	}
}

func (s *OrderService) CreateOrder(ctx context.Context, userID string, req *openapi.OrderCreate) (*openapi.OrderResponse, error) {
	lastOp, err := s.orderRepo.GetLastUserOperation(ctx, userID, "CREATE_ORDER")
	if err != nil {
		return nil, err
	}
	if lastOp != nil && !lastOp.IsZero() && time.Since(*lastOp) < time.Duration(s.limitMin)*time.Minute {
		return nil, errors.New("ORDER_LIMIT_EXCEEDED")
	}

	hasActive, err := s.orderRepo.HasActiveOrder(ctx, userID)
	if err != nil {
		return nil, err
	}
	if hasActive {
		return nil, errors.New("ORDER_HAS_ACTIVE")
	}

	var items []openapi.OrderItem
	total := 0.0
	for _, itemReq := range req.Items {
		prodID, err := uuid.Parse(itemReq.ProductId)
		if err != nil {
			return nil, errors.New("INVALID_PRODUCT_ID")
		}

		product, err := s.productRepo.GetProductByID(ctx, prodID)
		if err != nil {
			return nil, errors.New("PRODUCT_NOT_FOUND")
		}

		if product.Status != "ACTIVE" {
			return nil, errors.New("PRODUCT_INACTIVE")
		}

		if product.Stock < itemReq.Quantity {
			return nil, errors.New("INSUFFICIENT_STOCK")
		}

		if err := s.productRepo.AdjustStock(ctx, itemReq.ProductId, -int(itemReq.Quantity)); err != nil {
			return nil, err
		}

		itemReq.PriceAtOrder = float64(product.Price)
		items = append(items, itemReq)
		total += float64(itemReq.Quantity) * float64(product.Price)
	}

	orderResp, err := s.orderRepo.CreateOrder(ctx, &openapi.OrderCreate{
		UserId: userID,
	}, items)
	if err != nil {
		for _, item := range items {
			s.productRepo.AdjustStock(ctx, item.ProductId, int(item.Quantity))
		}
		return nil, err
	}

	if err := s.orderRepo.InsertUserOperation(ctx, nil, userID, "CREATE_ORDER"); err != nil {
		return nil, err
	}

	orderResp.TotalAmount = total
	orderResp.DiscountAmount = 0
	return orderResp, nil
}

func (s *OrderService) GetOrderByID(ctx context.Context, orderID string) (*openapi.OrderResponse, error) {
	id, err := uuid.Parse(orderID)
	if err != nil {
		return nil, errors.New("INVALID_ORDER_ID")
	}
	return s.orderRepo.GetOrderByID(ctx, id)
}

func (s *OrderService) GetActiveOrder(ctx context.Context, userID string) (*openapi.OrderResponse, error) {
	return s.orderRepo.GetActiveOrderByUser(ctx, userID)
}

func (s *OrderService) UpdateOrder(ctx context.Context, orderID string, updatedItems []openapi.OrderItem) (*openapi.OrderResponse, error) {
	id, err := uuid.Parse(orderID)
	if err != nil {
		return nil, errors.New("INVALID_ORDER_ID")
	}

	order, err := s.orderRepo.GetOrderByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if order.Status != "CREATED" {
		return nil, errors.New("ORDER_CANNOT_BE_UPDATED")
	}

	for _, item := range updatedItems {
		prodID, err := uuid.Parse(item.ProductId)
		if err != nil {
			return nil, errors.New("INVALID_PRODUCT_ID")
		}

		product, err := s.productRepo.GetProductByID(ctx, prodID)
		if err != nil {
			return nil, errors.New("PRODUCT_NOT_FOUND")
		}

		if product.Status != "ACTIVE" {
			return nil, errors.New("PRODUCT_INACTIVE")
		}

		if product.Stock < item.Quantity {
			return nil, errors.New("INSUFFICIENT_STOCK")
		}
	}

	for _, item := range order.Items {
		if err := s.productRepo.AdjustStock(ctx, item.ProductId, int(item.Quantity)); err != nil {
			return nil, err
		}
	}

	for _, item := range updatedItems {
		if err := s.productRepo.AdjustStock(ctx, item.ProductId, -int(item.Quantity)); err != nil {
			for _, rollbackItem := range updatedItems {
				if rollbackItem.ProductId == item.ProductId {
					break
				}
				s.productRepo.AdjustStock(ctx, rollbackItem.ProductId, int(rollbackItem.Quantity))
			}
			for _, oldItem := range order.Items {
				s.productRepo.AdjustStock(ctx, oldItem.ProductId, -int(oldItem.Quantity))
			}
			return nil, err
		}
	}

	return s.orderRepo.UpdateOrder(ctx, id, updatedItems)
}

func (s *OrderService) CancelOrder(ctx context.Context, orderID string) error {
	id, err := uuid.Parse(orderID)
	if err != nil {
		return errors.New("INVALID_ORDER_ID")
	}

	order, err := s.orderRepo.GetOrderByID(ctx, id)
	if err != nil {
		return err
	}

	if order.Status != "CREATED" && order.Status != "PAYMENT_PENDING" {
		return errors.New("ORDER_CANNOT_BE_CANCELED")
	}

	for _, item := range order.Items {
		if err := s.productRepo.AdjustStock(ctx, item.ProductId, int(item.Quantity)); err != nil {
			return err
		}
	}

	return s.orderRepo.CancelOrder(ctx, nil, id)
}

func (s *OrderService) DeleteOrder(ctx context.Context, orderID string) error {
	id, err := uuid.Parse(orderID)
	if err != nil {
		return errors.New("INVALID_ORDER_ID")
	}

	order, err := s.orderRepo.GetOrderByID(ctx, id)
	if err != nil {
		return err
	}

	if order.Status != "CREATED" {
		return errors.New("ORDER_CANNOT_BE_DELETED")
	}

	for _, item := range order.Items {
		if err := s.productRepo.AdjustStock(ctx, item.ProductId, int(item.Quantity)); err != nil {
			return err
		}
	}

	return s.orderRepo.DeleteOrder(ctx, id)
}