package example

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Module struct {
	Handler *ExampleHandler
}

func InitModule(db *gorm.DB) *Module {
	repo := NewExampleRepo(db)
	service := NewExampleService(repo)
	handler := NewExampleHandler(service)

	return &Module{
		Handler: handler,
	}

}

func (m *Module) Routes(router *gin.RouterGroup) {
	example := router.Group("/example")
	example.POST("/", m.Handler.Create)
}
