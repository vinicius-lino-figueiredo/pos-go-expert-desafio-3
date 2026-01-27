package handler

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vinicius-lino-figueiredo/pos-go-expert-desafio-3/internal/db"
)

// Handler TODO
type Handler struct {
	*gin.Engine
	q *db.Queries
}

// NewHandler TODO
func NewHandler(q *db.Queries) http.Handler {
	h := &Handler{
		Engine: gin.New(),
		q:      q,
	}
	h.POST("/order", h.CreateOrder)
	h.GET("/order", h.ListOrders)
	return h
}

// CreateOrder TODO
func (h *Handler) CreateOrder(ctx *gin.Context) {
	var input Order
	if err := ctx.BindJSON(&input); err != nil {
		return
	}

	log.Println("creating order with http", input.ID)
	order, err := h.q.CreateOrder(ctx, db.CreateOrderParams{
		ID:         input.ID,
		Price:      input.Price,
		Tax:        input.Tax,
		FinalPrice: input.FinalPrice,
	})
	log.Println("created order with http", input.ID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	ctx.JSON(
		http.StatusCreated,
		Order{
			ID:         order.ID,
			Price:      order.Price,
			Tax:        order.Tax,
			FinalPrice: order.FinalPrice,
		},
	)
}

// ListOrders TODO
func (h *Handler) ListOrders(ctx *gin.Context) {
	log.Println("listing orders with http")
	orders, err := h.q.ListOrders(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	log.Println("listed orders with http")

	res := make([]Order, len(orders))

	for n, order := range orders {
		res[n] = Order{
			ID:         order.ID,
			Price:      order.Price,
			Tax:        order.Tax,
			FinalPrice: order.FinalPrice,
		}
	}

	ctx.JSON(http.StatusOK, res)

}

// Order TODO
type Order struct {
	ID         string  `json:"id"`
	Price      float64 `json:"price"`
	Tax        float64 `json:"tax"`
	FinalPrice float64 `json:"finalPrice"`
}
