package api

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type UserController struct {
}

func (user UserController) Get(c *gin.Context) {
	//获取session值
	session := sessions.Default(c)
	username := session.Get("username")
	c.String(http.StatusOK, "获取一个用户%v", username)
}

func (user UserController) List(c *gin.Context) {
	//设置session值
	session := sessions.Default(c)
	session.Set("username", "张三")
	session.Save()
	c.String(http.StatusOK, "用户列表")
}

func (user UserController) Add(c *gin.Context) {
	c.String(http.StatusOK, "用户列表")
}

func (user UserController) Edit(c *gin.Context) {
	c.String(http.StatusOK, "用户列表")
}
