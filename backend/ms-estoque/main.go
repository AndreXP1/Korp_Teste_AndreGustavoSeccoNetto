package main

import(
	"log"
	"ms-estoque/config"
	"ms-estoque/handler"
	"ms-estoque/repository"

	"github.com/gin-gonic/gin"
)

func main() {
	db, err := config.NewDBPool()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	productRepo := repository.NewProductRepository(db)
	productHandler := handler.NewProductHandler(productRepo)

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"service": "ms-estoque", "status": "ok"})
	})

	r.GET("/products", productHandler.ListProducts)
	r.POST("/products", productHandler.CreateProduct)
	r.PATCH("/products/:code/decrease", productHandler.DecreaseBalance)

	if err := r.Run(":8081"); err != nil {
		log.Fatal(err)
	}
}