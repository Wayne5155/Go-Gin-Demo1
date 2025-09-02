package Home

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserController struct {
}

func (user UserController) UserList(c *gin.Context) {

	username, _ := c.Get("username") //中间件中共享数据
	v, _ := username.(string)

	fmt.Println(v)
	c.String(http.StatusOK, "用户列表页面")
}
