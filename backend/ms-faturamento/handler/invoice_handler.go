package handler

import (
	"ms-faturamento/client"
	"ms-faturamento/model"
	"ms-faturamento/repository"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type InvoiceHandler struct {
	repo        *repository.InvoiceRepository
	stockClient *client.StockClient
}

func NewInvoiceHandler(repo *repository.InvoiceRepository, StockClient *client.StockClient) *InvoiceHandler {
	return &InvoiceHandler{repo: repo, stockClient: StockClient}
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

func (h *InvoiceHandler) GetInvoice(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}

	inv, err := h.repo.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "nota não encontrada"})
		return
	}
	c.JSON(http.StatusOK, inv)
}

func (h *InvoiceHandler) PrintInvoice(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}

	inv, err := h.repo.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "nota não encontrada"})
		return
	}

	if inv.Status != "OPEN" {
		c.JSON(http.StatusConflict, gin.H{"error": "somente notas ABERTAS podem ser impressas"})
		return
	}
	
	for _, item := range inv.Items {
		if err := h.stockClient.DecreaseBalance(c.Request.Context(), item.ProductCode, item.Quantity); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error":  "falha ao atualizar estoque; nota permanece OPEN",
				"detail": err.Error(),
			})
			return
		}
	}

	if err := h.repo.CloseIfOpen(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "nota impressa com sucesso", "status": "CLOSED"})
}

func (h *InvoiceHandler) ListInvoices(c *gin.Context) {
	invoices, err := h.repo.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao listar notas"})
		return
	}
	c.JSON(http.StatusOK, invoices)
}