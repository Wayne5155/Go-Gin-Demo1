package admin

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	BaseController
}

func (con UserController) Index(c *gin.Context) {

	c.String(http.StatusOK, "后台用户首页")
}

func (con UserController) Add(c *gin.Context) {
	c.String(http.StatusOK, "添加用户")
}
