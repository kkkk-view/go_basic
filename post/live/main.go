package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/xid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type LoginRequest struct {
	Name     string `form:"name"`
	Password string `form:"pass"`
}

var (
// tokenMap = sync.Map{}
)

const (
	COOKIE_NAME = "auth"
)

func Login(ctx *gin.Context) {
	// 获取前端传过来的参数
	name := ctx.PostForm("name")
	password := ctx.PostForm("pass")
	// 对参数进行合法性校验
	if len(name) < 2 {
		ctx.String(http.StatusBadRequest, "用户名太短")
		return
	}

	//var request LoginRequest
	//ctx.ShouldBind(&request)  // 参数绑定和校验

	// 查询数据库
	user, err := GetPasswordByName(name)
	if err == nil {
		// $2a$10$YBfWlrTDlUNDj7PyrYLTlu5eb4GwJfvNT5s3hMcR7iWP7GQtYGfXy
		// 123456  --hash-->   frg4398t9
		// (123456 + Salt) --hash-->  38r38r82   Bcrypt
		if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
			ctx.String(http.StatusBadRequest, "用户名或密码错误")
		} else {
			log.Println("登录成功")
			uid := user.Id
			token := xid.New().String()
			//tokenMap.Store(token, uid)
			GetRedisClient().Set(token, uid, 7*24*time.Hour)
			// 响应头
			ctx.SetCookie(COOKIE_NAME, token, 7*86400, "/", "localhost", false, true)

			ctx.String(http.StatusOK, "登录成功") // 响应体
		}
	} else {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			ctx.String(http.StatusBadRequest, "用户名不存在")
		} else {
			ctx.String(http.StatusInternalServerError, "系统异常")
		}
	}
}

// kill -2 $pid
func ListenSignal() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	sig := <-ch
	fmt.Printf("接收到信号 %s, 准备终止go进程\n", sig.String())

	// 收尾工作
	CloseDB()

	os.Exit(0) // 结束go进程
}

// Auth 登录验证的中间件
func Auth(ctx *gin.Context) {
	cookie, err := ctx.Request.Cookie(COOKIE_NAME)
	if err != nil {
		log.Printf("没传cookie %s", COOKIE_NAME)
		ctx.Redirect(http.StatusTemporaryRedirect, "/login")
		ctx.Abort() // 中止
		return
	}
	token := cookie.Value
	result := GetRedisClient().Get(token)
	//if v, exists := tokenMap.Load(token); !exists {
	if result.Err() != nil {
		log.Printf("非法的token %s", token)
		ctx.Redirect(http.StatusTemporaryRedirect, "/login")
		ctx.Abort() // 中止
		return
	} else {
		if v, err := result.Int(); err != nil {
			log.Printf("uid不是int: %#v", v)
		} else {
			log.Printf("uid=%d", v)
			ctx.Set("uid", v)
		}
		//if uid, ok := v.(int); ok {
		//	log.Printf("uid=%d", uid)
		//	ctx.Set("uid", uid)
		//} else {
		//	log.Printf("uid不是int: %#v", v)
		//}
	}
}

func main() {
	go ListenSignal()

	router := gin.Default()
	// 加载模板文件
	router.LoadHTMLGlob("post/live/views/*.html")
	// 路由
	router.GET("/login", func(context *gin.Context) {
		context.HTML(http.StatusOK, "login.html", nil)
	})
	router.POST("/login/submit", Login)
	router.GET("/center", Auth, func(context *gin.Context) {
		if v, exists := context.Get("uid"); exists {
			if uid, ok := v.(int); ok {
				context.String(http.StatusOK, strconv.Itoa(uid)+" 登录成功")
				return
			}
		}
		context.String(http.StatusOK, "登录成功")
	})
	// 启动web server
	if err := router.Run("127.0.0.1:1234"); err != nil {
		panic(err)
	}
}

// go run ./post/live
