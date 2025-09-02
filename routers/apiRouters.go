package routers

import (
	"go-gin-demo1/controllers/api"
	"net/http"

	"github.com/gin-gonic/gin"
)

func ApiRoutersInit(router *gin.Engine) {
	apiRouter := router.Group("/api")

	apiRouter.GET("/", api.UserController{}.Get)

	apiRouter.GET("/userList", api.UserController{}.List)

	apiRouter.GET("/user/add", api.UserController{}.Add)

	apiRouter.GET("/user/edit", api.UserController{}.Edit)

	apiRouter.GET("/user/del", func(ctx *gin.Context) {
		ctx.String(http.StatusOK, "这是一个api接口")
	})

}
