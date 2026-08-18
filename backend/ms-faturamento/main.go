package main

import (
	"log"

	"ms-faturamento/config"
	"ms-faturamento/handler"
	"ms-faturamento/repository"

	"github.com/gin-gonic/gin"
)

func main() {
	db, err := config.NewDBPool()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	invoiceRepo := repository.NewInvoiceRepository(db)
	invoiceHandler := handler.NewInvoiceHandler(invoiceRepo)

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"service": "ms-faturamento", "status": "ok"})
	})

	r.POST("/invoices", invoiceHandler.CreateInvoice)
	r.GET("/invoices/:id", invoiceHandler.GetInvoice)

	if err := r.Run(":8082");
	err != nil {
		log.Fatal(err)
	}
}
