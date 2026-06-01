package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"final_homework/pb" // 引入共享的通信契约

	"github.com/gin-contrib/cors" // 确保引入了 cors 包
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"


)

// LoginReq 定义接收前端 HTTP JSON 的结构体
type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}
// 接收前端提问的结构体
	type AskAIReq struct {
		Question string `json:"question" binding:"required"`
	}
func main() {
	// =====================================================================
	// 1. 初始化 gRPC 客户端 (作为拨号者，连接底层的 Logic 服务)
	// =====================================================================
	// 本地开发测试不使用 SSL 证书，所以使用 insecure.NewCredentials()
	conn, err := grpc.NewClient("127.0.0.1:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("❌ 无法连接到 Logic 服务: %v", err)
	}
	defer conn.Close()

	// 实例化我们在 .proto 中定义的客户端
	grpcClient := pb.NewRecruitmentServiceClient(conn)
	log.Println("✅ 成功连上 Logic 底层服务 gRPC 通道 (端口 50051)")

	// =====================================================================
	// 2. 初始化 Gin Web 网关 (对外面向前端的 HTTP 服务)
	// =====================================================================
	r := gin.Default()
	// ==========================================
	// 配置全局跨域 (CORS) 中间件
	// ==========================================
	r.Use(cors.New(cors.Config{
		// 1. 允许访问的源
		// 大作业或本地开发期间，写 "*" 允许所有是最快的。
		// 真实企业生产环境中，这里必须写死前端的真实域名，如 []string{"https://hr.yourdomain.com"}
		AllowAllOrigins: true,

		// 2. 允许前端使用的 HTTP 请求方法
		// 必须包含 PUT，因为咱们的 OSS 上传需要用到它！OPTIONS 是给浏览器预检用的。
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},

		// 3. 允许前端请求中携带的自定义 Header
		// 极其重要：必须加上 "Authorization"！因为稍后咱们的 JWT Token 就是放在这个 Header 里传过来的。
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},

		// 4. 允许前端通过 JavaScript 读取到的响应头
		ExposeHeaders: []string{"Content-Length"},

		// 5. 是否允许携带凭证（如 Cookies）
		AllowCredentials: true,

		// 6. 预检请求 (OPTIONS) 的结果缓存时间
		// 这样浏览器就不需要每次发 POST 前都去发一遍 OPTIONS 探路了，极大地提升了接口性能。
		MaxAge: 12 * time.Hour,
	}))
	// 定义 HTTP POST 登录接口
	r.POST("/api/login", func(c *gin.Context) {
		var req LoginReq
		// 校验前端传来的 JSON 格式是否正确 (类似 Node.js 里的 req.body 校验)
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误，请提供正确的 username 和 password"})
			return
		}

		// 组装要发给底层的 gRPC 请求参数
		grpcReq := &pb.LoginRequest{
			Username: req.Username,
			Password: req.Password,
		}

		// 【微服务高级技巧】：设置一个 5 秒的超时上下文。
		// 为什么？如果底层数据库死锁或查询太慢，我们不能让网关层一直傻等，必须及时掐断返回错误。
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		// 🚀 呼叫底层 Logic 服务！
		resp, err := grpcClient.Login(ctx, grpcReq)
		if err != nil {
			log.Printf("❌ gRPC 远程调用失败: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "底层业务服务异常"})
			return
		}

		// 将底层的响应包装成标准的 RESTful JSON 返回给前端
		c.JSON(http.StatusOK, gin.H{
			"code":    200,
			"message": resp.Message,
			"data": gin.H{
				"user_id": resp.UserId,
				"token":   resp.Token,
				"role":    resp.Role,
			},
		})
	})
	// 假设这个接口叫 /api/oss/sign
	r.GET("/api/oss/sign", func(c *gin.Context) {
		// 真实业务中，user_id 应该从 JWT token 里解析出来。
		// 目前测试阶段，我们先从 Query 参数里拿 ?user_id=1&filename=简历.pdf
		// 这里假设你已经写了 JWT 中间件（下一步我们要做的），现在先硬编码模拟一下：
		userID := int64(1) // 假设当前登录的用户 ID 是 1
		fileName := c.Query("filename")

		if fileName == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请提供 filename 参数"})
			return
		}

		// 呼叫底层的 gRPC
		grpcReq := &pb.GetOSSSignRequest{
			UserId:   userID,
			FileName: fileName,
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		resp, err := grpcClient.GetOSSPreSignedUrl(ctx, grpcReq)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取签名失败"})
			return
		}

		// 如果被底层的格式校验拦截了
		if resp.UploadUrl == "" {
			c.JSON(http.StatusForbidden, gin.H{"error": resp.Message})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"code": 200,
			"data": gin.H{
				"upload_url": resp.UploadUrl, // 前端拿着这个去发 PUT
				"object_key": resp.ObjectKey, // 前端把这个存进自己的 candidate_profiles 表里
			},
			"message": resp.Message,
		})
	})


// 暴露给前端的 AI 问答 HTTP 接口
	r.POST("/api/ai/ask", func(c *gin.Context) {
		var req AskAIReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请提供 question 参数"})
			return
		}

		// 组装 gRPC 请求，因为刚才跳过了 JWT，这里先模拟当前提问的 HR_ID 是 1
		grpcReq := &pb.AskAIRequest{
			HrId:     1, 
			Question: req.Question,
		}

		// ⚠️ 核心注意点：大模型思考和查数据库需要时间，绝不能用之前的 5 秒！
		// 这里将超时时间延长到 30 秒，防止网关过早掐断连接。
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// 呼叫底层 gRPC 的 AI 服务
		resp, err := grpcClient.AskAI(ctx, grpcReq)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "AI 服务异常: " + err.Error()})
			return
		}

		// 将 AI 的回答返回给前端
		c.JSON(http.StatusOK, gin.H{
			"code": 200,
			"data": resp.Answer,
		})
	})

	// =====================================================================
	// 3. 启动网关服务，监听 8080 端口
	// =====================================================================
	log.Println("🚀 Web 网关服务已启动，正在监听外网 HTTP 端口 :8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("❌ Web 服务启动失败: %v", err)
	}
}
