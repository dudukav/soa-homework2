package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	openapi "github.com/GIT_USER_ID/GIT_REPO_ID/go"
	"github.com/GIT_USER_ID/GIT_REPO_ID/internal/service"
)

type ProductHandler struct {
	service *service.ProductService
}

func NewProductHandler(s *service.ProductService) *ProductHandler {
	return &ProductHandler{service: s}
}

func (h *ProductHandler) GetProducts(w http.ResponseWriter, r *http.Request) {
	limit := 20
	offset := 0

	products, err := h.service.GetProducts(r.Context(), limit, offset)
	if err != nil {
		http.Error(w, `{"error_code":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

func (h *ProductHandler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	product, err := h.service.GetProductByID(r.Context(), id)
	if err != nil {
		http.Error(w, `{"error_code":"PRODUCT_NOT_FOUND"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}

func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req openapi.ProductCreate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error_code":"INVALID_REQUEST","message":"invalid JSON"}`, http.StatusBadRequest)
		return
	}

	product, err := h.service.CreateProduct(r.Context(), &req)
	if err != nil {
		http.Error(w, `{"error_code":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}