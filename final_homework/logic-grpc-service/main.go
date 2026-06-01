package main

import (
	"fmt"
	"log"
	"net"

	"final_homework/pb"          // 引入共享的工作区 pb 契约
	"logic-grpc-service/service" // 引入我们刚刚写的完整业务逻辑

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func initEnv() {
	if err := godotenv.Load(); err != nil {
		log.Println("未找到 .env 文件，使用系统环境变量")
	}
}

func main() {
	initEnv()

	fmt.Println("==================================================")
	fmt.Println("        智能招聘系统 - Logic 核心业务微服务          ")
	fmt.Println("==================================================")

	// 1. 初始化并连接 Docker 中的 MySQL 数据库
	// 请确保此处的 root:123456 和你的 Docker 账密完全一致
	dsn := "root:123456@tcp(127.0.0.1:3306)/smart_recruitment?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ MySQL 连接失败! 请确认 Docker 容器是否开启。错误: %v", err)
	}

	// 验证网络互通
	sqlDB, _ := db.DB()
	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("❌ 数据库 Ping 失败: %v", err)
	}
	fmt.Println("✅ [MySQL] 数据库底层网络通信完全畅通...")

	// 2. 创建并打开本地的 TCP 监听端口 (50051)
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("❌ 端口 50051 监听失败: %v", err)
	}
	fmt.Println("✅ [Network] 成功监听 gRPC 内部控制端口 :50051...")

	// 3. 实例化 gRPC 服务器
	grpcServer := grpc.NewServer()

	// 4. 依赖注入：实例化我们的业务逻辑类，并把上面的 db 传进去
	recruitmentService := &service.RecruitmentServiceServerImpl{
		DB: db,
	}

	// 5. 将服务注册到 gRPC 运行时中
	pb.RegisterRecruitmentServiceServer(grpcServer, recruitmentService)

	fmt.Println("🚀 [Success] Logic 核心服务已全力就绪，等待 Web 网关调用...")
	fmt.Println("==================================================")

	// 6. 启动阻塞服务
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("❌ gRPC 服务运行崩溃: %v", err)
	}
}
