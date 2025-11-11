package app

import (
	"github.com/backend-kart-challenge/internal/coupon"
	orderHandler "github.com/backend-kart-challenge/internal/order/handler"
	orderRepo "github.com/backend-kart-challenge/internal/order/repository"
	orderService "github.com/backend-kart-challenge/internal/order/service"
	productHandler "github.com/backend-kart-challenge/internal/product/handler"
	productRepo "github.com/backend-kart-challenge/internal/product/repository"
	productService "github.com/backend-kart-challenge/internal/product/service"

	"github.com/backend-kart-challenge/pkg/auth"
	"github.com/backend-kart-challenge/pkg/config"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func SetupServer(cfg *config.Config, db *gorm.DB, log *zap.Logger, cv coupon.CouponValidator) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// setup modules
	productRepo := productRepo.NewRepository(db)
	productService := productService.NewService(productRepo)
	productHandler := productHandler.NewHandler(productService)

	orderRepo := orderRepo.NewRepository(db)
	orderService := orderService.NewService(orderRepo, productRepo, cv)
	orderHandler := orderHandler.NewHandler(orderService)

	// routes
	r.GET("/product", productHandler.ListProducts)
	r.GET("/product/:productId", productHandler.GetProduct)

	r.GET("/bearer-token", orderHandler.GetJWT)

	protected := r.Group("/")
	protected.Use(auth.JWTMiddleware(cfg.JWTSecret))
	protected.POST("/order", orderHandler.PlaceOrder)

	return r
}
