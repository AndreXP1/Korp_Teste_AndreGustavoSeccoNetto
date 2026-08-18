package handler

import (
	"ms-faturamento/model"
	"ms-faturamento/repository"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type InvoiceHandler struct {
	repo *repository.InvoiceRepository
}

func NewInvoiceHandler(repo *repository.InvoiceRepository) *InvoiceHandler {
	return &InvoiceHandler{repo: repo}
}

func (h *InvoiceHandler) CreateInvoice(c *gin.Context) {
	var input struct {
		Items []struct {
			ProductCode string `json:"product_code"`
			Quantity    int    `json:"quantity"`
		} `json:"items"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "json inválido"})
		return
	}
	var items []model.InvoiceItem
	for _, i := range input.Items {
		if i.ProductCode == "" || i.Quantity <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "product_code e quantity (>0) são obrigatórios"})
			return
		}
		items = append(items, model.InvoiceItem{
			ProductCode: i.ProductCode,
			Quantity:    i.Quantity,
		})
	}

	inv, err := h.repo.Create(c.Request.Context(), items)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, inv)
}

func (h *InvoiceHandler) GetInvoice(c *gin.Context){
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}

	inv, err := h.repo.GetByID(c.Request.Context(), id)
	if err != nil{
		c.JSON(http.StatusNotFound, gin.H{"error": "nota não encontrada"})
		return
	}
	c.JSON(http.StatusOK, inv)
}