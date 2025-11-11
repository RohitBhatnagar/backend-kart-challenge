package order

import (
	"errors"
	"net/http"
	"time"

	orderErr "github.com/backend-kart-challenge/internal/order"
	"github.com/backend-kart-challenge/internal/order/model"
	order "github.com/backend-kart-challenge/internal/order/service"
	"github.com/backend-kart-challenge/pkg/validate"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type Handler struct {
	svc order.Service
}

func NewHandler(s order.Service) *Handler { return &Handler{svc: s} }

func (h *Handler) PlaceOrder(c *gin.Context) {
	var dto model.Order
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := validate.Validator.Struct(&dto); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.Place(c, &dto); err != nil {
		if errors.Is(err, orderErr.ErrFailedToValidateCoupon) || errors.Is(err, orderErr.ErrInValidCoupon) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, dto)
}

func (h *Handler) GetJWT(c *gin.Context) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  "1234567890",
		"name": "Rohit Bhatnagar",
		"role": "admin",
		"exp":  time.Now().Add(time.Hour * 1).Unix(),
	})

	tokenString, _ := token.SignedString([]byte("supersecret"))
	c.JSON(http.StatusOK, tokenString)
}
