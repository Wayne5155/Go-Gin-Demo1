package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

func InitMiddleware(c *gin.Context) {

	c.Set("username", "张三") //中间件共享数据

	fmt.Println("1-我是一个中间件")

	c.Next() //调用下个函数，再回来这里，这里就可以计算请时长

	//c.Abort() //终止请求，用来做拦截器

	fmt.Println("2- 我是一个中间件")
}

func InitMiddlewareTow(c *gin.Context) {

	//在协和中不能直接使用context,需要copy一下
	ctx := c.Copy()
	go func() {
		time.Sleep(2 * time.Second)
		fmt.Println("Done ! in Path", ctx.Request.URL.Path)
	}()

	fmt.Println("1-我是一个中间件Tow")
	c.Next()
	fmt.Println("2-我是一个中间件Tow")
}
