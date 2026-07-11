package controllers

import (
	"encoding/json"
	"net/http"

	"github.com/yta-ux/gerenciamento-loja/model"
	"github.com/yta-ux/gerenciamento-loja/services"
)

type OrderController struct {
	orderService *services.OrderService
}

func NewOrderController(s *services.OrderService) *OrderController {
	return &OrderController{orderService: s}
}

func (c *OrderController) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ClientID string `json:"client_id"`
		Items    []struct {
			ProductID string `json:"product_id"`
			Quantity  int    `json:"quantity"`
		} `json:"items"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var items []model.ItemOrder
	for _, item := range req.Items {
		items = append(items, model.ItemOrder{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	order, err := c.orderService.CreateOrder(r.Context(), req.ClientID, items)
	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, order)
}

func (c *OrderController) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	order, err := c.orderService.GetByID(r.Context(), id)
	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, order)
}

func (c *OrderController) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	orders, err := c.orderService.List(r.Context(), limit, offset)
	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, orders)
}

func (c *OrderController) Pay(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := c.orderService.PayOrder(r.Context(), id)
	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "order paid successfully"})
}

func (c *OrderController) Cancel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := c.orderService.CancelOrder(r.Context(), id)
	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "order canceled successfully"})
}
