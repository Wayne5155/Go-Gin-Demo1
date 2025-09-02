package routers

import (
	"go-gin-demo1/controllers/admin"
	"net/http"

	"github.com/gin-gonic/gin"
)

func AdminRoutersInit(router *gin.Engine) {
	adminRouter := router.Group("/admin")
	{
		//后台
		adminRouter.GET("/", func(ctx *gin.Context) {
			ctx.HTML(http.StatusOK, "admin/index.html", gin.H{
				"title": "首页",
			})
		})

		adminRouter.GET("/user", admin.UserController{}.Index)
		adminRouter.GET("/user/add", admin.UserController{}.Add)
	}
}
