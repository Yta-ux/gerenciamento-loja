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

type CreateOrderItemRequest struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type CreateOrderRequest struct {
	ClientID string                   `json:"client_id"`
	Items    []CreateOrderItemRequest `json:"items"`
}

// Create godoc
// @Summary      Criar um novo pedido
// @Description  Registra um novo pedido no sistema, valida o estoque e faz a reserva dos itens.
// @Tags         Pedidos
// @Accept       json
// @Produce      json
// @Param        request body      CreateOrderRequest  true  "Dados do pedido e itens"
// @Success      201  {object}     model.Order
// @Failure      400  {object}     controllers.ErrorResponse "invalid request body or quantity"
// @Failure      404  {object}     controllers.ErrorResponse "client or product not found"
// @Failure      409  {object}     controllers.ErrorResponse "insufficient stock"
// @Failure      500  {object}     controllers.ErrorResponse "internal server error"
// @Router       /pedidos [post]
func (c *OrderController) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateOrderRequest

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

// GetByID godoc
// @Summary      Buscar pedido por ID
// @Description  Retorna os detalhes completos de um pedido, incluindo seus itens.
// @Tags         Pedidos
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "ID do pedido (UUID)"
// @Success      200  {object}  model.Order
// @Failure      404  {object}  controllers.ErrorResponse "order not found"
// @Failure      500  {object}  controllers.ErrorResponse "internal server error"
// @Router       /pedidos/{id} [get]
func (c *OrderController) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	order, err := c.orderService.GetByID(r.Context(), id)
	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, order)
}

// List godoc
// @Summary      Listar pedidos com paginação
// @Description  Retorna uma lista paginada de pedidos cadastrados no sistema.
// @Tags         Pedidos
// @Accept       json
// @Produce      json
// @Param        limit   query     int  false  "Quantidade limite de registros (padrão: 10)"
// @Param        offset  query     int  false  "Quantidade de registros a pular (padrão: 0)"
// @Success      200     {array}   model.Order
// @Failure      500     {object}  controllers.ErrorResponse "internal server error"
// @Router       /pedidos [get]
func (c *OrderController) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)
	orders, err := c.orderService.List(r.Context(), limit, offset)
	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, orders)
}

// ListPaidOrders godoc
// @Summary      Listar pedidos pagos
// @Description  Retorna uma lista paginada de pedidos filtrados pelo status PAID.
// @Tags         Pedidos
// @Accept       json
// @Produce      json
// @Param        limit   query     int  false  "Quantidade limite de registros (padrão: 10)"
// @Param        offset  query     int  false  "Quantidade de registros a pular (padrão: 0)"
// @Success      200     {array}   model.Order
// @Failure      500     {object}  controllers.ErrorResponse "internal server error"
// @Router       /pedidos/pagos [get]
func (c *OrderController) ListPaidOrders(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)

	order, err := c.orderService.Filter(r.Context(), limit, offset, func(o model.Order) bool {
		return o.Status == model.StatusPaid
	})

	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, order)
}

// Pay godoc
// @Summary      Confirmar pagamento de um pedido
// @Description  Altera o status de um pedido PENDING para PAID.
// @Tags         Pedidos
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "ID do pedido (UUID)"
// @Success      200  {object}  controllers.MessageResponse "order paid successfully"
// @Failure      400  {object}  controllers.ErrorResponse "invalid status transition"
// @Failure      404  {object}  controllers.ErrorResponse "order not found"
// @Failure      500  {object}  controllers.ErrorResponse "internal server error"
// @Router       /pedidos/{id}/pagar [post]
func (c *OrderController) Pay(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := c.orderService.PayOrder(r.Context(), id)
	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "order paid successfully"})
}

// Cancel godoc
// @Summary      Cancelar um pedido
// @Description  Altera o status de um pedido PENDING para CANCELED e devolve os itens ao estoque de produtos.
// @Tags         Pedidos
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "ID do pedido (UUID)"
// @Success      200  {object}  controllers.MessageResponse "order canceled successfully"
// @Failure      400  {object}  controllers.ErrorResponse "invalid status transition"
// @Failure      404  {object}  controllers.ErrorResponse "order not found"
// @Failure      500  {object}  controllers.ErrorResponse "internal server error"
// @Router       /pedidos/{id}/cancelar [post]
func (c *OrderController) Cancel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := c.orderService.CancelOrder(r.Context(), id)
	if err != nil {
		respondWithError(w, mapErrorToHTTPStatus(err), err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "order canceled successfully"})
}
