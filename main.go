package main

import (
	"go-gin-demo1/models"
	"go-gin-demo1/routers"
	"text/template"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	//自定义模板函数（注意要放在加载模板前）
	router.SetFuncMap(template.FuncMap{
		"UnixToTime": models.UnixToTime,
	})

	//router.LoadHTMLFiles("templates/*") //这个不行
	router.LoadHTMLGlob("templates/**/*") //这个才行,/**/加一层目录了在，根目录下的不行
	router.Static("/static", "./static")  //配置静态文件路由(第一个参数是静态路由命名，第二个参数是路径)

	//router.Use() //全局中间件

	//配置session 中间件
	//store := redis.NewStore(10,"tcp","localhost:6379","","",[]byte("secret")) //redis方式的session
	store := cookie.NewStore([]byte("secret")) //基于cookie的session
	router.Use(sessions.Sessions("mySession", store))

	//路由分组，并迁移到外面
	routers.AdminRoutersInit(router)
	routers.ApiRoutersInit(router)
	routers.DefaultRoutersInit(router)

	router.Run()
}
