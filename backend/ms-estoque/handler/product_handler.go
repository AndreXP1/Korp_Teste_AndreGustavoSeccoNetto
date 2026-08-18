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

func (h *ProductHandler) DecreaseBalance(c *gin.Context){
	code := c.Param("code")

	var input struct {
		Quantity int `json:"quantity"`
	}
	if err := c.ShouldBindBodyWithJSON(&input); err != nil || input.Quantity <= 0{
		c.JSON(http.StatusBadRequest, gin.H{"error": "quantity deve ser maior que 0"})
		return
	}

	err := h.repo.DecreaseBalanceByCode(c.Request.Context(), code, input.Quantity)
	if err != nil{
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "saldo atualizado com sucesso"})
}

