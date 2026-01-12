package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"strconv"
	"time"
	"virtual-host-panel/internal/config"
	"virtual-host-panel/internal/models"
	"virtual-host-panel/internal/services"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserHandler struct {
	db          *gorm.DB
	userService *services.UserService
}

func NewUserHandler(db *gorm.DB, cfg *config.Config) *UserHandler {
	return &UserHandler{
		db:          db,
		userService: services.NewUserService(db, cfg),
	}
}

// 创建用户接口
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req models.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// 使用用户服务创建用户
	response, err := h.userService.CreateUser(req.WebSpaceLimit, req.DBSpaceLimit, req.DomainLimit)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(response)
}

// 用户登录接口
func (h *UserHandler) Login(c *fiber.Ctx) error {
	var req models.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// 查找用户
	var user models.User
	if err := h.db.Where("username = ?", req.Username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(401).JSON(fiber.Map{"error": "Invalid credentials"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Database error"})
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid credentials"})
	}

	// 生成简单的token（实际项目中应该使用JWT）
	token := generateRandomString(32)

	response := models.LoginResponse{
		Token: token,
		User:  user,
	}

	return c.JSON(response)
}

// 获取用户统计信息
func (h *UserHandler) GetUserStats(c *fiber.Ctx) error {
	username := c.Get("X-Username") // 从请求头获取用户名
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	stats, err := h.userService.GetUserStats(username)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(stats)
}

// 获取域名列表
func (h *UserHandler) GetDomains(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	domains, err := h.userService.GetDomains(username)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(domains)
}

// 添加域名
func (h *UserHandler) AddDomain(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	var req models.AddDomainRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if err := h.userService.AddDomain(username, &req); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Domain added successfully"})
}

// 删除域名
func (h *UserHandler) DeleteDomain(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	domain := c.Params("domain")
	if domain == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Domain parameter is required"})
	}

	if err := h.userService.DeleteDomain(username, domain); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Domain deleted successfully"})
}

// 修改密码
func (h *UserHandler) ChangePassword(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	var req models.ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if err := h.userService.ChangePassword(username, &req); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Password changed successfully"})
}

// 生成随机字符串
func generateRandomString(length int) string {
	bytes := make([]byte, length/2)
	if _, err := rand.Read(bytes); err != nil {
		// 如果随机数生成失败，使用时间戳作为后备
		return fmt.Sprintf("token%d", time.Now().Unix())
	}
	return hex.EncodeToString(bytes)[:length]
}

// 获取文件列表
func (h *UserHandler) GetFileList(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	path := c.Query("path", "/")
	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 100)

	fileList, err := h.userService.GetFileList(username, path, page, limit)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fileList)
}

// 获取文件内容
func (h *UserHandler) GetFileContent(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	filePath := c.Query("path")
	if filePath == "" {
		return c.Status(400).JSON(fiber.Map{"error": "File path is required"})
	}

	content, err := h.userService.GetFileContent(username, filePath)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(content)
}

// 保存文件内容
func (h *UserHandler) SaveFileContent(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	var req struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if err := h.userService.SaveFileContent(username, req.Path, req.Content); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "File saved successfully"})
}

// 创建文件
func (h *UserHandler) CreateFile(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	var req struct {
		Path string `json:"path"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if err := h.userService.CreateFile(username, req.Path); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "File created successfully"})
}

// 创建文件夹
func (h *UserHandler) CreateFolder(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	var req struct {
		Path string `json:"path"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if err := h.userService.CreateFolder(username, req.Path); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Folder created successfully"})
}

// 删除文件
func (h *UserHandler) DeleteFile(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	var req struct {
		Path string `json:"path"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if err := h.userService.DeleteFile(username, req.Path); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "File deleted successfully"})
}

// 重命名文件
func (h *UserHandler) RenameFile(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	var req struct {
		OldPath string `json:"old_path"`
		NewPath string `json:"new_path"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if err := h.userService.RenameFile(username, req.OldPath, req.NewPath); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "File renamed successfully"})
}

// 复制文件
func (h *UserHandler) CopyFile(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	var req struct {
		SourcePath string `json:"source_path"`
		TargetPath string `json:"target_path"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if err := h.userService.CopyFile(username, req.SourcePath, req.TargetPath); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "File copied successfully"})
}

// 移动文件
func (h *UserHandler) MoveFile(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	var req struct {
		SourcePath string `json:"source_path"`
		TargetPath string `json:"target_path"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if err := h.userService.MoveFile(username, req.SourcePath, req.TargetPath); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "File moved successfully"})
}

// 检查文件上传状态
func (h *UserHandler) CheckUploadFile(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	var req struct {
		FilePath string `json:"file_path"`
		FileName string `json:"file_name"`
		FileSize int64  `json:"file_size"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	uploadedSize, err := h.userService.CheckUploadFile(username, req.FilePath, req.FileName, req.FileSize)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"code": 1, "size": uploadedSize})
}

// 分片上传文件
func (h *UserHandler) ChunkUploadFile(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	// 获取表单数据
	filePath := c.FormValue("file_path")
	fileName := c.FormValue("file_name")
	fileSize, _ := strconv.ParseInt(c.FormValue("file_size"), 10, 64)
	start, _ := strconv.ParseInt(c.FormValue("start"), 10, 64)

	// 获取文件数据
	fileHeader, err := c.FormFile("chunk")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "No file uploaded"})
	}

	file, err := fileHeader.Open()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to open file"})
	}
	defer file.Close()

	fileData, err := io.ReadAll(file)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to read file"})
	}

	result, err := h.userService.ChunkUploadFile(username, filePath, fileName, fileSize, start, fileData)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	// 如果返回的是数字，表示还需要继续上传
	if nextStart, ok := result.(int64); ok {
		return c.JSON(fiber.Map{"error": 0, "size": nextStart})
	}

	// 如果返回的是响应对象，表示上传完成
	return c.JSON(fiber.Map{"error": 1, "size": 1, "msg": "上传成功！"})
}

// 简单文件上传
func (h *UserHandler) UploadFile(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	// 获取表单数据
	filePath := c.FormValue("file_path")

	// 调试：打印所有表单字段
	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Failed to parse multipart form: " + err.Error()})
	}

	// 打印所有字段名
	fmt.Printf("Form fields: %+v\n", form.Value)
	fmt.Printf("Form files: %+v\n", form.File)

	// 获取文件
	fileHeader, err := c.FormFile("file")
	if err != nil {
		// 调试：检查是否有其他文件字段
		fmt.Printf("Available file fields: %+v\n", form.File)
		return c.Status(400).JSON(fiber.Map{"error": "No file uploaded: " + err.Error()})
	}

	file, err := fileHeader.Open()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to open file"})
	}
	defer file.Close()

	fileData, err := io.ReadAll(file)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to read file"})
	}

	err = h.userService.UploadFile(username, filePath, fileHeader.Filename, fileData)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "File uploaded successfully"})
}

// 获取运行目录
func (h *UserHandler) GetRunPath(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	resp, err := h.userService.GetRunPath(username)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

// 设置运行目录
func (h *UserHandler) SetRunPath(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	var req struct {
		RunPath string `json:"run_path"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if err := h.userService.SetRunPath(username, req.RunPath); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Run path set successfully"})
}

// 获取默认文档
func (h *UserHandler) GetIndex(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	indexList, err := h.userService.GetIndex(username)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"index": indexList})
}

// 设置默认文档
func (h *UserHandler) SetIndex(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	var req struct {
		Index string `json:"index"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if err := h.userService.SetIndex(username, req.Index); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Index set successfully"})
}

// 验证SSL证书
func (h *UserHandler) VerifyCertificate(c *fiber.Ctx) error {
	var req struct {
		Key  string `json:"key"`
		Cert string `json:"cert"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	resp, err := h.userService.VerifyCertificate(req.Key, req.Cert)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

// 设置SSL证书
func (h *UserHandler) SetSSL(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	var req struct {
		Type int    `json:"type"`
		Key  string `json:"key"`
		Csr  string `json:"csr"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if err := h.userService.SetSSL(username, req.Type, req.Key, req.Csr); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "SSL certificate set successfully"})
}

// 获取SSL证书
func (h *UserHandler) GetSSL(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	resp, err := h.userService.GetSSL(username)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

// 开启强制HTTPS
func (h *UserHandler) EnableHttpsRedirect(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	if err := h.userService.EnableHttpsRedirect(username); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "HTTPS redirect enabled successfully"})
}

// 关闭强制HTTPS
func (h *UserHandler) DisableHttpsRedirect(c *fiber.Ctx) error {
	username := c.Get("X-Username")
	if username == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	if err := h.userService.DisableHttpsRedirect(username); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "HTTPS redirect disabled successfully"})
}
