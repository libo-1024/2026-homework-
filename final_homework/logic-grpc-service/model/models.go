package model

import "time"

// User 用户基础表映射
type User struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Username  string    `gorm:"column:username;uniqueIndex;type:varchar(50)" json:"username"`
	Password  string    `gorm:"column:password;type:varchar(255)" json:"-"` // json:"-" 表示转化成JSON时隐藏密码，保障安全
	Role      int8      `gorm:"column:role;type:tinyint" json:"role"`       // 1:HR管理端, 2:候选人端
	CreatedAt time.Time `gorm:"column:created_at;default:CURRENT_TIMESTAMP" json:"created_at"`
}

// TableName 显式指定 User 结构体对应 MySQL 中的 users 表
// 为什么需要：默认情况下 GORM 会把结构体复数化（User 变 users），显式指定可以避免猜谜带来的 Bug
func (User) TableName() string {
	return "users"
}

// CandidateProfile 候选人结构化档案表映射
type CandidateProfile struct {
	ID           int64  `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID       int64  `gorm:"column:user_id;uniqueIndex" json:"user_id"` // 关联 users.id
	RealName     string `gorm:"column:real_name;type:varchar(50)" json:"real_name"`
	Phone        string `gorm:"column:phone;type:varchar(20)" json:"phone"`
	Education    string `gorm:"column:education;type:varchar(50)" json:"education"`
	University   string `gorm:"column:university;type:varchar(100)" json:"university"`
	Experience   string `gorm:"column:experience;type:text" json:"experience"`
	Skills       string `gorm:"column:skills;type:varchar(255)" json:"skills"`
	ResumeOssUrl string `gorm:"column:resume_oss_url;type:varchar(500)" json:"resume_oss_url"`
}

func (CandidateProfile) TableName() string {
	return "candidate_profiles"
}

// Job 岗位信息表映射
type Job struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	HrID        int64     `gorm:"column:hr_id;index" json:"hr_id"` // 关联 users.id，加 index 方便加速按 HR 查询
	Title       string    `gorm:"column:title;type:varchar(100)" json:"title"`
	Description string    `gorm:"column:description;type:text" json:"description"`
	Status      int8      `gorm:"column:status;type:tinyint;default:1" json:"status"` // 1:上架, 0:下架
	CreatedAt   time.Time `gorm:"column:created_at;default:CURRENT_TIMESTAMP" json:"created_at"`
}

func (Job) TableName() string {
	return "jobs"
}

// JobDelivery 岗位投递关联表映射
type JobDelivery struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	JobID       int64     `gorm:"column:job_id;index" json:"job_id"`
	CandidateID int64     `gorm:"column:candidate_id;index" json:"candidate_id"`
	Status      int8      `gorm:"column:status;type:tinyint;default:0" json:"status"` // 0:已投递, 1:HR已查看
	CreatedAt   time.Time `gorm:"column:created_at;default:CURRENT_TIMESTAMP" json:"created_at"`
}

func (JobDelivery) TableName() string {
	return "job_deliveries"
}

// AIChatHistory AI 对话历史记录表映射
type AIChatHistory struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	HrID        int64     `gorm:"column:hr_id;index" json:"hr_id"` // 绑定 HR 管理员账号 ID
	UserMessage string    `gorm:"column:user_message;type:text" json:"user_message"`
	AiResponse  string    `gorm:"column:ai_response;type:text" json:"ai_response"`
	CreatedAt   time.Time `gorm:"column:created_at;default:CURRENT_TIMESTAMP" json:"created_at"`
}

func (AIChatHistory) TableName() string {
	return "ai_chat_histories"
}
