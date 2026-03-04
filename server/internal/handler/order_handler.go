package handler

import (
	"encoding/json"
	"net/http"

	openapi "github.com/GIT_USER_ID/GIT_REPO_ID/go"
	"github.com/GIT_USER_ID/GIT_REPO_ID/internal/service"
	"github.com/go-chi/chi/v5"
)

type OrderHandler struct {
	orderService *service.OrderService
}

func NewOrderHandler(orderService *service.OrderService) *OrderHandler {
	return &OrderHandler{
		orderService: orderService,
	}
}

func GetUserID(r *http.Request) string {
	return r.Header.Get("X-User-ID")
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	userID := GetUserID(r)
	if userID == "" {
		http.Error(w, `{"error": "UNAUTHORIZED"}`, http.StatusUnauthorized)
		return
	}

	var req openapi.OrderCreate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "INVALID_REQUEST"}`, http.StatusBadRequest)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, `{"error": "ORDER_ITEMS_REQUIRED"}`, http.StatusBadRequest)
		return
	}

	order, err := h.orderService.CreateOrder(r.Context(), userID, &req)
	if err != nil {
		status := http.StatusBadRequest
		errMsg := err.Error()
		
		switch errMsg {
		case "ORDER_LIMIT_EXCEEDED", "ORDER_HAS_ACTIVE", "INVALID_PRODUCT_ID",
			 "PRODUCT_NOT_FOUND", "PRODUCT_INACTIVE", "INSUFFICIENT_STOCK":
			status = http.StatusBadRequest
		default:
			status = http.StatusInternalServerError
			errMsg = "INTERNAL_SERVER_ERROR"
		}
		
		http.Error(w, `{"error": "`+errMsg+`"}`, status)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(order)
}

func (h *OrderHandler) GetOrderByID(w http.ResponseWriter, r *http.Request) {
	userID := GetUserID(r)
	if userID == "" {
		http.Error(w, `{"error": "UNAUTHORIZED"}`, http.StatusUnauthorized)
		return
	}

	orderID := chi.URLParam(r, "orderId")
	if orderID == "" {
		http.Error(w, `{"error": "ORDER_ID_REQUIRED"}`, http.StatusBadRequest)
		return
	}

	order, err := h.orderService.GetOrderByID(r.Context(), orderID)
	if err != nil {
		http.Error(w, `{"error": "ORDER_NOT_FOUND"}`, http.StatusNotFound)
		return
	}

	if order.UserId != userID {
		http.Error(w, `{"error": "FORBIDDEN"}`, http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

func (h *OrderHandler) GetActiveOrder(w http.ResponseWriter, r *http.Request) {
	userID := GetUserID(r)
	if userID == "" {
		http.Error(w, `{"error": "UNAUTHORIZED"}`, http.StatusUnauthorized)
		return
	}

	order, err := h.orderService.GetActiveOrder(r.Context(), userID)
	if err != nil {
		http.Error(w, `{"error": "INTERNAL_SERVER_ERROR"}`, http.StatusInternalServerError)
		return
	}

	if order == nil {
		http.Error(w, `{"error": "NO_ACTIVE_ORDER"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

func (h *OrderHandler) UpdateOrder(w http.ResponseWriter, r *http.Request) {
	userID := GetUserID(r)
	if userID == "" {
		http.Error(w, `{"error": "UNAUTHORIZED"}`, http.StatusUnauthorized)
		return
	}

	orderID := chi.URLParam(r, "orderId")
	if orderID == "" {
		http.Error(w, `{"error": "ORDER_ID_REQUIRED"}`, http.StatusBadRequest)
		return
	}

	order, err := h.orderService.GetOrderByID(r.Context(), orderID)
	if err != nil {
		http.Error(w, `{"error": "ORDER_NOT_FOUND"}`, http.StatusNotFound)
		return
	}
	if order.UserId != userID {
		http.Error(w, `{"error": "FORBIDDEN"}`, http.StatusForbidden)
		return
	}

	var req struct {
		Items []openapi.OrderItem `json:"items"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "INVALID_REQUEST"}`, http.StatusBadRequest)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, `{"error": "ORDER_ITEMS_REQUIRED"}`, http.StatusBadRequest)
		return
	}

	updatedOrder, err := h.orderService.UpdateOrder(r.Context(), orderID, req.Items)
	if err != nil {
		status := http.StatusBadRequest
		errMsg := err.Error()
		
		switch errMsg {
		case "ORDER_CANNOT_BE_UPDATED", "INVALID_PRODUCT_ID", "PRODUCT_NOT_FOUND",
			 "PRODUCT_INACTIVE", "INSUFFICIENT_STOCK":
			status = http.StatusBadRequest
		default:
			status = http.StatusInternalServerError
			errMsg = "INTERNAL_SERVER_ERROR"
		}
		
		http.Error(w, `{"error": "`+errMsg+`"}`, status)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedOrder)
}

func (h *OrderHandler) CancelOrder(w http.ResponseWriter, r *http.Request) {
	userID := GetUserID(r)
	if userID == "" {
		http.Error(w, `{"error": "UNAUTHORIZED"}`, http.StatusUnauthorized)
		return
	}

	orderID := chi.URLParam(r, "orderId")
	if orderID == "" {
		http.Error(w, `{"error": "ORDER_ID_REQUIRED"}`, http.StatusBadRequest)
		return
	}

	order, err := h.orderService.GetOrderByID(r.Context(), orderID)
	if err != nil {
		http.Error(w, `{"error": "ORDER_NOT_FOUND"}`, http.StatusNotFound)
		return
	}
	if order.UserId != userID {
		http.Error(w, `{"error": "FORBIDDEN"}`, http.StatusForbidden)
		return
	}

	if err := h.orderService.CancelOrder(r.Context(), orderID); err != nil {
		status := http.StatusBadRequest
		errMsg := err.Error()
		
		switch errMsg {
		case "ORDER_CANNOT_BE_CANCELED":
			status = http.StatusBadRequest
		default:
			status = http.StatusInternalServerError
			errMsg = "INTERNAL_SERVER_ERROR"
		}
		
		http.Error(w, `{"error": "`+errMsg+`"}`, status)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *OrderHandler) DeleteOrder(w http.ResponseWriter, r *http.Request) {
	userID := GetUserID(r)
	if userID == "" {
		http.Error(w, `{"error": "UNAUTHORIZED"}`, http.StatusUnauthorized)
		return
	}

	orderID := chi.URLParam(r, "orderId")
	if orderID == "" {
		http.Error(w, `{"error": "ORDER_ID_REQUIRED"}`, http.StatusBadRequest)
		return
	}

	order, err := h.orderService.GetOrderByID(r.Context(), orderID)
	if err != nil {
		http.Error(w, `{"error": "ORDER_NOT_FOUND"}`, http.StatusNotFound)
		return
	}
	if order.UserId != userID {
		http.Error(w, `{"error": "FORBIDDEN"}`, http.StatusForbidden)
		return
	}

	if err := h.orderService.DeleteOrder(r.Context(), orderID); err != nil {
		status := http.StatusBadRequest
		errMsg := err.Error()
		
		switch errMsg {
		case "ORDER_CANNOT_BE_DELETED":
			status = http.StatusBadRequest
		default:
			status = http.StatusInternalServerError
			errMsg = "INTERNAL_SERVER_ERROR"
		}
		
		http.Error(w, `{"error": "`+errMsg+`"}`, status)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}