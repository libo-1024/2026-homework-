package service

import (
	"context"
	"errors"
	"final_homework/pb" // 引入公共的 pb 契约
	"fmt"
	"log"
	"logic-grpc-service/model" // 引入我们之前写好的 GORM 模型
	"logic-grpc-service/utils"
	"os"
	"time"

	"encoding/json"
	"path/filepath"
	"strings"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/schema"
	"gorm.io/gorm"
)

// 记得在文件顶部 import

// RecruitmentServiceServerImpl 结构体定义
type RecruitmentServiceServerImpl struct {
	pb.UnimplementedRecruitmentServiceServer
	DB *gorm.DB // 核心：注入 GORM 数据库实例，让所有方法都能读写 MySQL
}

// 1. 真实登录逻辑 (包含自动注册，方便作业调试)
func (s *RecruitmentServiceServerImpl) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	log.Printf("[gRPC Logic] 收到登录请求: 用户名 = %s", req.Username)

	var user model.User
	// 去数据库查询该用户是否存在
	err := s.DB.Where("username = ?", req.Username).First(&user).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 作业便利设计：如果用户不存在，直接视为自动注册（真实业务中通常会报错，这里为了方便你登录多账号测试）
		log.Printf("[gRPC Logic] 用户不存在，正在自动注册新账号...")

		// 默认注册为 HR 角色(1)，如果是特殊命名如 "candidate" 开头则设为候选人(2)
		roleType := int8(1)
		if req.Username == "candidate" || len(req.Username) >= 9 && req.Username[:9] == "candidate" {
			roleType = 2
		}

		user = model.User{
			Username:  req.Username,
			Password:  req.Password, // 注意：真实项目需用 bcrypt 加密，大作业中简化处理
			Role:      roleType,
			CreatedAt: time.Now(),
		}
		if createErr := s.DB.Create(&user).Error; createErr != nil {
			return &pb.LoginResponse{UserId: 0, Message: "自动注册失败"}, createErr
		}
		log.Printf("[gRPC Logic] 自动注册成功，ID: %d, 角色: %d", user.ID, user.Role)
	} else if err != nil {
		return &pb.LoginResponse{UserId: 0, Message: "数据库查询异常"}, err
	} else {
		// 用户存在，校验密码
		if user.Password != req.Password {
			return &pb.LoginResponse{UserId: 0, Message: "密码错误，拒绝登录"}, nil
		}
	}

	// 签发 JWT 令牌 (这里先用一个包含用户 ID 的字符串代替，第五战役我们再完善标准 JWT)
	realJWTToken, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		log.Printf("[gRPC Logic] JWT 签发失败: %v", err)
		return &pb.LoginResponse{UserId: 0, Message: "系统内部错误，令牌生成失败"}, err
	}

	return &pb.LoginResponse{
		UserId:  user.ID,
		Token:   realJWTToken, // 返回真实的 Base64 编码 Token
		Role:    int32(user.Role),
		Message: "登录成功",
	}, nil
}

// 2. HR 发布岗位逻辑
func (s *RecruitmentServiceServerImpl) CreateJob(ctx context.Context, req *pb.CreateJobRequest) (*pb.CreateJobResponse, error) {
	log.Printf("[gRPC Logic] HR ID %d 正在发布岗位: %s", req.HrId, req.Title)

	// 构造 GORM 模型对象
	newJob := model.Job{
		HrID:        req.HrId,
		Title:       req.Title,
		Description: req.Description,
		Status:      1, // 1 代表默认上架
		CreatedAt:   time.Now(),
	}

	// 真实写入 MySQL jobs 表
	if err := s.DB.Create(&newJob).Error; err != nil {
		log.Printf("[gRPC Logic] 岗位写入数据库失败: %v", err)
		return &pb.CreateJobResponse{JobId: 0, Message: "发布失败，数据库异常"}, err
	}

	return &pb.CreateJobResponse{
		JobId:   newJob.ID,
		Message: "岗位发布成功！",
	}, nil
}

// 3. 候选人投递简历逻辑（硬性要求：未完善资料或无简历，直接拦截）
func (s *RecruitmentServiceServerImpl) DeliverJob(ctx context.Context, req *pb.DeliverJobRequest) (*pb.DeliverJobResponse, error) {
	log.Printf("[gRPC Logic] 候选人 ID %d 尝试投递岗位 ID %d", req.CandidateId, req.JobId)

	// 核心拦截规则：去 candidate_profiles 表查一下这个人有没有结构化档案
	var profile model.CandidateProfile
	err := s.DB.Where("user_id = ?", req.CandidateId).First(&profile).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 拦截：没有建档案，直接弹窗拦截
		log.Printf("[gRPC Logic] 投递被拦截：候选人未填写结构化档案")
		return &pb.DeliverJobResponse{
			Success: false,
			Message: "投递失败：请先在前端完善个人结构化资料！",
		}, nil
	} else if err != nil {
		return &pb.DeliverJobResponse{Success: false, Message: "系统忙，请稍后再试"}, err
	}

	// 拦截：如果档案里的 resume_oss_url 为空，说明没上传简历
	if profile.ResumeOssUrl == "" {
		log.Printf("[gRPC Logic] 投递被拦截：候选人未上传云端简历")
		return &pb.DeliverJobResponse{
			Success: false,
			Message: "投递失败：请先上传合规的 PDF/DOC 简历文件！",
		}, nil
	}

	// 通过拦截校验，真实写入岗位投递关联表 job_deliveries
	delivery := model.JobDelivery{
		JobID:       req.JobId,
		CandidateID: req.CandidateId,
		Status:      0, // 0: 已投递
		CreatedAt:   time.Now(),
	}

	if err := s.DB.Create(&delivery).Error; err != nil {
		return &pb.DeliverJobResponse{Success: false, Message: "投递落库失败"}, err
	}

	return &pb.DeliverJobResponse{
		Success: true,
		Message: "投递成功！HR 将会收到您的云端简历。",
	}, nil
}

// 4. AI 智能对话问答窗口逻辑 (包含联动查询 MySQL 真实业务数据)
// =========================================================================
// [内部工具函数]：供大模型调用的“锤子”。当 AI 决定要查数据时，我们会帮它跑这个函数。
// =========================================================================
func executeStatTool(db *gorm.DB, argsJSON string) string {
	log.Printf("🤖 [AI 触发了工具调用] 传入参数: %s", argsJSON)

	// 解析 AI 传过来的 JSON 参数
	var params map[string]string
	_ = json.Unmarshal([]byte(argsJSON), &params)
	queryType := params["query_type"]

	var count int64
	if queryType == "jobs" {
		db.Table("jobs").Where("status = ?", 1).Count(&count)
		return fmt.Sprintf("【数据库真实返回】：当前在招岗位总数为 %d 个", count)
	} else if queryType == "deliveries" {
		db.Table("job_deliveries").Count(&count)
		return fmt.Sprintf("【数据库真实返回】：当前系统收到的总投递人次为 %d 人", count)
	}
	return "未知的查询类型，请检查参数"
}

// =========================================================================
// 4. AI 智能对话问答窗口逻辑 (Eino + Qwen Function Calling 真实落地)
// =========================================================================
func (s *RecruitmentServiceServerImpl) AskAI(ctx context.Context, req *pb.AskAIRequest) (*pb.AskAIResponse, error) {
	log.Printf("[gRPC Logic] 收到 HR (ID:%d) 发起的 AI 提问: %s", req.HrId, req.Question)

	// 1. 初始化千问大模型客户端 (使用 Eino 的 OpenAI 兼容模式)
	apiKey := os.Getenv("ALIYUN_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("ALIYUN_API_KEY 未配置")
	}
	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1",
		APIKey:  apiKey,
		Model:   "qwen-plus", // 推荐使用 qwen-plus
	})
	if err != nil {
		return nil, fmt.Errorf("AI 模型初始化失败: %v", err)
	}

	// 2. 为大模型定义“工具说明书” (兼容 Eino 强类型 API)
	statTool := &schema.ToolInfo{
		Name: "get_recruitment_statistics",
		Desc: "查询招聘系统的宏观数据。当用户询问岗位数量、投递人数等统计信息时，必须调用此工具。",
		// 【核心修复】：使用 Eino 官方的类型构造器来描述参数
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"query_type": {
				Type:     schema.String, // 告诉大模型这是一个字符串类型
				Desc:     "查询类型，必须是 'jobs'(查岗位数) 或 'deliveries'(查投递数)",
				Required: true, // 必填项
			},
		}),
	}
	// 将工具绑定到模型上
	chatModel.BindTools([]*schema.ToolInfo{statTool})

	// 3. 构建对话历史 (系统人设 + 用户的提问)
	messages := []*schema.Message{
		{
			Role:    schema.System,
			Content: "你是一名资深的 HR 业务助理。请根据用户的提问，调用工具获取后台真实数据来回答。回答要专业、简练。",
		},
		{
			Role:    schema.User,
			Content: req.Question,
		},
	}

	// ================== 【第一轮对话：让大模型思考】 ==================
	log.Printf("🤖 [第一轮] 正在将问题发送给 Qwen 思考...")
	firstResp, err := chatModel.Generate(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("AI 思考失败: %v", err)
	}

	// 将 AI 的第一轮回复加入对话历史 (维持上下文)
	messages = append(messages, firstResp)

	var finalAnswer string

	// 判断大模型是否决定调用工具 (Function Calling)
	if len(firstResp.ToolCalls) > 0 {
		toolCall := firstResp.ToolCalls[0]
		log.Printf("🤖 [思考结果] AI 决定调用工具: %s", toolCall.Function.Name)

		// 4. 【核心动作】：Go 后端代替 AI 跑数据库查询
		var toolResult string
		if toolCall.Function.Name == "get_recruitment_statistics" {
			toolResult = executeStatTool(s.DB, toolCall.Function.Arguments)
		} else {
			toolResult = "找不到该工具"
		}
		log.Printf("🤖 [工具执行完毕] 返回给 AI 的结果: %s", toolResult)

		// 5. 把查询到的真实数据包装成 Tool 角色，发回给大模型
		messages = append(messages, &schema.Message{
			Role:       schema.Tool,
			Content:    toolResult,
			ToolCallID: toolCall.ID, // 必须告诉 AI 这是哪个调用的结果
		})

		// ================== 【第二轮对话：让大模型总结】 ==================
		log.Printf("🤖 [第二轮] 带着真实数据，让 Qwen 生成最终人类语言回复...")
		secondResp, err := chatModel.Generate(ctx, messages)
		if err != nil {
			return nil, fmt.Errorf("AI 总结失败: %v", err)
		}
		finalAnswer = secondResp.Content
	} else {
		// 如果大模型觉得不需要查数据库（比如只是普通的闲聊），直接拿第一轮的结果
		log.Printf("🤖 [思考结果] AI 认为不需要查数据库，直接回答。")
		finalAnswer = firstResp.Content
	}

	// 6. 将最终回答记录到 MySQL (大作业要求)
	chatLog := model.AIChatHistory{
		HrID:        req.HrId,
		UserMessage: req.Question,
		AiResponse:  finalAnswer,
		CreatedAt:   time.Now(),
	}
	s.DB.Create(&chatLog)

	// 7. 返回给网关层
	return &pb.AskAIResponse{
		Answer: finalAnswer,
	}, nil
}

// 5. 获取 OSS 私有上传签名
func (s *RecruitmentServiceServerImpl) GetOSSPreSignedUrl(ctx context.Context, req *pb.GetOSSSignRequest) (*pb.GetOSSSignResponse, error) {
	log.Printf("[gRPC Logic] 用户 %d 请求上传文件: %s", req.UserId, req.FileName)

	// 1. 安全拦截：文件格式强限制
	// 获取文件的后缀名 (包含点，例如 .pdf)

	ext := strings.ToLower(filepath.Ext(req.FileName))
	if ext != ".pdf" && ext != ".doc" && ext != ".docx" {
		log.Printf("[gRPC Logic] 非法文件格式被拦截: %s", ext)
		return &pb.GetOSSSignResponse{
			UploadUrl: "",
			ObjectKey: "",
			Message:   "非法的文件格式，仅支持 PDF、DOC、DOCX 简历上传！",
		}, nil
	}

	// 2. 调用我们刚才写的 OSS 工具类，生成签名
	// 注意引入你刚刚写的 utils 包

	uploadUrl, objectKey, err := utils.GenerateOSSPutSign(req.UserId, ext)
	if err != nil {
		log.Printf("[gRPC Logic] OSS 签名生成失败: %v", err)
		return nil, err
	}

	log.Printf("[gRPC Logic] OSS 签名生成成功，ObjectKey: %s", objectKey)

	// 3. 返回给网关层 (最终交给前端)
	return &pb.GetOSSSignResponse{
		UploadUrl: uploadUrl,
		ObjectKey: objectKey,
		Message:   "签名获取成功，请使用 PUT 方法直接上传至云端",
	}, nil
}
