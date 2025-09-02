package app

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type App struct {
	engine *gin.Engine
}

func NewApp() *App {
	return &App{engine: gin.Default()}
}

func (a *App) Init() {
	a.engine.GET("/pong", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"status": "pong",
		})
	})
}

func (a *App) Run() {
	a.engine.Run(":3000")
}
