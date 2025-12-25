package ginlearning

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/redis"
	"github.com/gin-gonic/gin"
)

var store redis.Store

// 定义中间
func MiddleWare() gin.HandlerFunc {
	return func(c *gin.Context) {
		t := time.Now()
		fmt.Println("中间件开始执行了")
		// 设置变量到Context的key中，可以通过Get()取
		c.Set("key", "中间件")

		//c.Next()

		status := c.Writer.Status()
		fmt.Println("中间件执行完毕", status)
		t2 := time.Since(t)
		fmt.Println("time:", t2)
	}
}
func authMidleWare() gin.HandlerFunc {
	return func(c *gin.Context) {
		cookie, err := c.Cookie("name")
		if err != nil || cookie != "yanghao" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "auth failed"})
			c.Abort()
		}

		c.Next()
		return
	}
}

func Start() {
	// 1.创建路由
	// 默认使用了2个中间件Logger(), Recovery()
	r := gin.Default()
	//store redis.Store,_ = redis.NewStore(10, "tcp", ":6379", "", []byte("123456"))
	store, _ = redis.NewStore(10, "tcp", ":6379", "", "123456")
	r.Use(sessions.Sessions("sessionName", store))
	// 注册中间件
	r.Use(MiddleWare())
	r.GET("/login", loginProcess)
	r.GET("/home", authMidleWare(), homeProcess)
	r.GET("/session", sessionProcessLogin)
	r.GET("/admin", admin)

	r.Run()
}

func sessionProcessLogin(c *gin.Context) {
	session := sessions.Default(c)
	session.Set("username", "yanghao")
	session.Set("password", "123456")
	session.Set("role", "admin")
	session.Save()
	c.JSON(200, gin.H{"msg": "login success"})
}

func admin(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("username")
	password := session.Get("password")
	role := session.Get("role")
	if role == "admin" {
		c.JSON(200, gin.H{
			"username": username,
			"password": password,
			"role":     role,
		})
	} else {
		c.JSON(200, gin.H{
			"msg": "no auth",
		})
	}
}

func loginProcess(c *gin.Context) {
	req, _ := c.Get("key")
	fmt.Println("key:", req)

	cookie, err := c.Cookie("name")
	if err != nil {
		fmt.Println("cookie is not exist")
		c.SetCookie("name", "yanghao", 120, "/", "", false, false)
	}
	fmt.Println("client cookie is:", cookie)
	// 页面接收
	c.JSON(200, gin.H{
		"cookie":  cookie,
		"request": req,
	})
	time.Sleep(time.Second)
}

func homeProcess(c *gin.Context) {
	// 页面接收
	c.JSON(200, gin.H{
		"data": "home",
	})
	time.Sleep(time.Second)
}
