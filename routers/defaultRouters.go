package routers

import (
	"encoding/xml"
	"fmt"
	"go-gin-demo1/middleware"
	"go-gin-demo1/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func DefaultRoutersInit(router *gin.Engine) {
	defaultRouter := router.Group("/") //路由分组

	defaultRouter.Use(middleware.InitMiddleware, middleware.InitMiddlewareTow) //使用中间件

	defaultRouter.GET("/ping", func(ctx *gin.Context) {
		//返回json格式
		ctx.JSON(200, gin.H{
			"message": "pong",
		})
	})

	//这是返回一个结构体
	defaultRouter.GET("/article", func(ctx *gin.Context) {

		a := &models.Article{
			Title:   "我是一个标题",
			Desc:    "描述",
			Content: "测试内容",
		}
		ctx.JSON(http.StatusOK, a)
		// ctx.JSONP(http.StatusOK,a) 跨域
	})

	//使用 AsciiJSON 生成具有转义的非 ASCII 字符的 ASCII-only JSON。
	defaultRouter.GET("/someJSON", func(ctx *gin.Context) {
		data := map[string]interface{}{
			"lang": "GO语言",
			"tag":  "<br>",
		}
		// 输出 : {"lang":"GO\u8bed\u8a00","tag":"\u003cbr\u003e"}
		ctx.AsciiJSON(http.StatusOK, data)
	})

	//使用了html模板
	defaultRouter.GET("/news", func(ctx *gin.Context) {
		a := &models.Article{
			Title:   "我是一个标题",
			Desc:    "描述",
			Content: "测试内容",
		}
		ctx.HTML(http.StatusOK, "default/news.html", gin.H{
			"title": "新闻页面",
			"news":  a,
		})
	})

	defaultRouter.GET("/", func(ctx *gin.Context) {

		fmt.Println("这是首页")
		//获取参数
		username := ctx.Query("username")
		age := ctx.Query("age")
		page := ctx.DefaultQuery("page", "1")

		fmt.Printf("username=%v age=%v page=%v", username, age, page)

		a := &models.Article{
			Title:   "我是一个标题",
			Desc:    "描述",
			Content: "测试内容",
		}

		ctx.HTML(http.StatusOK, "default/index.html", gin.H{
			"title":     "页面",
			"score":     89,
			"hobby":     []string{"吃饭", "睡觉", "写代码"},
			"testSlice": []string{},
			"news":      a,
			"date":      1629423555,
		})
	})

	defaultRouter.GET("/goods", func(ctx *gin.Context) {
		ctx.HTML(http.StatusOK, "default/goods.html", gin.H{
			"title": "这是商品页面",
			"price": 50,
		})
	})

	defaultRouter.GET("/user", func(ctx *gin.Context) {
		user := &models.UserInfo{}

		//传参绑定到结构体
		if err := ctx.ShouldBind(&user); err == nil {
			ctx.JSON(http.StatusOK, user)
		} else {
			ctx.JSON(http.StatusOK, gin.H{
				"err": err,
			})
		}
		//ctx.HTML(http.StatusOK, "default/user.html", gin.H{})
	})

	defaultRouter.POST("/doAddUser", func(ctx *gin.Context) {
		// username := ctx.PostForm("username")
		// pwd := ctx.PostForm("pwd")
		user := &models.UserInfo{}
		//传参绑定到结构体
		if err := ctx.ShouldBind(user); err == nil {
			ctx.JSON(http.StatusOK, user)
		} else {
			ctx.JSON(http.StatusOK, gin.H{
				"err": err,
			})
		}

	})

	// 获取postXMl的数据
	defaultRouter.POST("/xml", func(ctx *gin.Context) {
		postData, _ := ctx.GetRawData() //获取到原始的数据
		article := &models.Article{}
		err := xml.Unmarshal(postData, article)
		if err == nil {
			ctx.JSON(http.StatusOK, article)
		} else {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"err": err,
			})
		}
	})

}
