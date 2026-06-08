package example

import (
	"nama_proyek/internal/entity"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ExampleHandler struct {
	service *ExampleService
}

func NewExampleHandler(service *ExampleService) *ExampleHandler {
	return &ExampleHandler{service: service}
}

func (h *ExampleHandler) Create(c *gin.Context) {
	var example entity.Example
	
	// 1. Validasi / Bind Request Body JSON
	if err := c.ShouldBindJSON(&example); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 2. Panggil layer Service (Gunakan sintaks if-statement yang benar)
	if err := h.service.Create(&example); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 3. Response Sukses (201 Created)
	c.JSON(http.StatusCreated, gin.H{"message": "Example created successfully"})
}