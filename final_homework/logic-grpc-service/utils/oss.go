package utils

import (
	"fmt"
	"strings"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

// ⚠️ 导师小贴士：
// 在真实企业中，以下 4 个配置绝不能硬编码，必须写在 .env 或者 YAML 配置文件里。
// 大作业要求：敏感配置统一写入独立配置文件，禁止硬编码提交。
// 这里为了让你能最快跑通，先写在这里，跑通后记得抽离出去哦！
const (
	// Endpoint: 你在阿里云控制台 Bucket 概览里看到的“外网访问 Endpoint” (去掉前面的 https://)
	// 例如: oss-cn-hangzhou.aliyuncs.com
	OSSEndpoint = ""

	// AccessKey: 阿里云右上角头像 -> AccessKey 管理里生成的
	OSSAccessKeyId     = ""
	OSSAccessKeySecret = ""

	// BucketName: 你刚创建的 Bucket 名称
	OSSBucketName = "libo-resume"
)

// GenerateOSSPutSign 生成用于前端直接 PUT 上传的签名 URL
// 参数 fileExt: 文件后缀名 (如 .pdf)
// 参数 userID: 用于做文件夹隔离
func GenerateOSSPutSign(userID int64, fileExt string) (uploadUrl string, objectKey string, err error) {
	client, err := oss.New(OSSEndpoint, OSSAccessKeyId, OSSAccessKeySecret)
	if err != nil {
		return "", "", fmt.Errorf("创建 OSS 客户端失败: %v", err)
	}

	bucket, err := client.Bucket(OSSBucketName)
	if err != nil {
		return "", "", fmt.Errorf("获取 Bucket 失败: %v", err)
	}

	timestamp := time.Now().Unix()
	objectKey = fmt.Sprintf("resumes/user_%d/%d%s", userID, timestamp, strings.ToLower(fileExt))

	// ================= 新增逻辑开始 =================
	// 根据文件后缀名，动态推断 Content-Type
	contentType := "application/octet-stream" // 默认二进制流
	if strings.ToLower(fileExt) == ".pdf" {
		contentType = "application/pdf"
	} else if strings.ToLower(fileExt) == ".doc" || strings.ToLower(fileExt) == ".docx" {
		contentType = "application/msword"
	}

	// 告诉阿里云：“前端等下一定会带这个 Content-Type 来，请把它加入签名校验规则中”
	options := []oss.Option{
		oss.ContentType(contentType),
	}
	// ================= 新增逻辑结束 =================

	// 注意这里最后多传了一个 options 参数
	signedURL, err := bucket.SignURL(objectKey, oss.HTTPPut, 15*60, options...)
	if err != nil {
		return "", "", fmt.Errorf("生成签名 URL 失败: %v", err)
	}

	return signedURL, objectKey, nil
}
