package handler

import (
	"net/http"

	"ms-estoque/model"
	"ms-estoque/repository"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	repo *repository.ProductRepository
}

func NewProductHandler(repo *repository.ProductRepository) *ProductHandler {
	return &ProductHandler{repo: repo}
}

func (h *ProductHandler) ListProducts(c *gin.Context) {
	products, err := h.repo.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao listar produtos"})
		return
	}
	c.JSON(http.StatusOK, products)
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var input struct {
		Code        string `json:"code"`
		Description string `json:"description"`
		Balance     int    `json:"balance"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "json inválido"})
		return
	}
	if input.Code == "" || input.Description == "" || input.Balance < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "code, description e balance são obrigatórios"})
		return
	}

	created, err := h.repo.Create(c.Request.Context(), model.Product{
		Code:        input.Code,
		Description: input.Description,
		Balance:     input.Balance,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "erro ao criar produto"})
		return
	}

	c.JSON(http.StatusCreated, created)
}
