package product

import (
	"net/http"

	product "github.com/backend-kart-challenge/internal/product/service"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc product.Service
}

func NewHandler(s product.Service) *Handler { return &Handler{svc: s} }

func (h *Handler) ListProducts(c *gin.Context) {
	prods, err := h.svc.List(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, prods)
}

func (h *Handler) GetProduct(c *gin.Context) {
	id := c.Param("productId")
	p, err := h.svc.Get(c, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}
	c.JSON(http.StatusOK, p)
}
