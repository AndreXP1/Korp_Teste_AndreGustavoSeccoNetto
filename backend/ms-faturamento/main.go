package main

import (
	"log"
	"os"

	"ms-faturamento/client"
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

	stockURL := os.Getenv("STOCK_SERVICE_URL")
	if stockURL == "" {
		stockURL = "http://localhost:8081"
	}

	invoiceRepo := repository.NewInvoiceRepository(db)
	stockClient := client.NewStockClient(stockURL)
	invoiceHandler := handler.NewInvoiceHandler(invoiceRepo, stockClient)

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"service": "ms-faturamento", "status": "ok"})
	})
	
	r.POST("/invoices", invoiceHandler.CreateInvoice)
	r.POST("/invoices/:id/print", invoiceHandler.PrintInvoice)
	r.GET("/invoices/:id", invoiceHandler.GetInvoice)
	r.GET("/invoices", invoiceHandler.ListInvoices)
	
	if err := r.Run(":8082"); err != nil {
		log.Fatal(err)
	}
}
