package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"virtual-host-panel/internal/config"
	"virtual-host-panel/internal/models"
	"virtual-host-panel/pkg/baota"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	db     *gorm.DB
	config *config.Config
	baota  *baota.Client
}

func NewUserService(db *gorm.DB, cfg *config.Config) *UserService {
	return &UserService{
		db:     db,
		config: cfg,
		baota:  baota.NewClient(cfg.BaotaURL, cfg.BaotaKey),
	}
}

func (s *UserService) CreateUser(webSpaceLimit, dbSpaceLimit float64, domainLimit int) (*models.CreateUserResponse, error) {
	// 生成随机用户名和密码
	username := generateRandomString(8)
	password := generateRandomString(12)

	// 使用临时域名创建站点，稍后会从宝塔获取真实域名
	tempDomain := fmt.Sprintf("%s.temp.temp", username)
	sitePath := fmt.Sprintf("%s/%s", s.config.BaotaRootPath, username)

	// 创建宝塔站点
	addDNSRecord := false
	ftp := true
	need404 := "0"
	needIndex := "0"

	siteReq := &baota.CreateSiteRequest{
		AddDNSRecord: &addDNSRecord,
		Codeing:      "utf8mb4",
		Datauser:     &username,
		Datapassword: &password,
		FTP:          &ftp,
		FTPUsername:  &username,
		FTPPassword:  &password,
		Need404:      &need404,
		NeedIndex:    &needIndex,
		Path:         sitePath,
		Port:         "80",
		PS:           "无",
		SQL:          "MySQL",
		Type:         "php",
		TypeID:       "0",
		Version:      "74",
		Webname:      fmt.Sprintf(`{"domain":"%s","domainlist":[],"count":0}`, tempDomain), // 宝塔API需要JSON格式
	}

	// 调用宝塔API创建站点
	var siteResp *baota.CreateSiteResponse
	var err error
	var actualDomain string = tempDomain // 默认使用临时域名

	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		siteResp, err = s.baota.CreateSite(siteReq)
		if err != nil {
			return nil, fmt.Errorf("failed to create site in Baota panel: %w", err)
		}

		// 如果站点创建成功，获取真实的域名列表
		if siteResp != nil && siteResp.SiteID != nil {
			siteID := int(*siteResp.SiteID)
			domains, err := s.baota.GetDomainList(siteID)
			if err == nil && len(domains) > 0 {
				// 使用第一个域名作为主域名
				actualDomain = domains[0].Name
			}
		}
	}

	// 加密密码
	hashedPassword, err := hashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// 创建用户记录，使用从宝塔获取的真实域名
	user := &models.User{
		Username:      username,
		Password:      hashedPassword,
		WebSpaceLimit: webSpaceLimit,
		DBSpaceLimit:  dbSpaceLimit,
		DomainLimit:   domainLimit, // 设置域名数量限制
		Status:        "active",
		Webname:       tempDomain,   // 保存宝塔项目名称（标识符）
		Domain:        actualDomain, // 使用从宝塔获取的真实域名
		SitePath:      sitePath,
		DatabaseHost:  s.config.BaotaHost,
		FTPHost:       s.config.BaotaHost,
	}

	// 如果宝塔API调用成功，保存返回的信息
	if siteResp != nil {
		if siteResp.SiteID != nil {
			siteID := int(*siteResp.SiteID)
			user.BaotaSiteID = &siteID
		}
		if siteResp.DatabaseName != nil {
			user.DatabaseName = siteResp.DatabaseName
		}
		if siteResp.DatabaseUser != nil {
			user.DatabaseUser = siteResp.DatabaseUser
		}
		if siteResp.DatabasePass != nil {
			user.DatabasePass = siteResp.DatabasePass
		}
		if siteResp.FTPUser != nil {
			user.FTPUser = siteResp.FTPUser
		}
		if siteResp.FTPPass != nil {
			user.FTPPass = siteResp.FTPPass
		}
	} else {
		return nil, err
	}

	// 保存到数据库
	if err := s.db.Create(user).Error; err != nil {
		return nil, fmt.Errorf("failed to save user to database: %w", err)
	}

	return &models.CreateUserResponse{
		Username: username,
		Password: password,
	}, nil
}

func (s *UserService) GetUserStats(username string) (*models.UserStats, error) {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("database error: %w", err)
	}

	// 获取当前的域名（从宝塔获取最新的域名列表，过滤临时域名）
	currentDomain := ""
	var webSpaceUsed, dbSpaceUsed float64
	var domainCount int

	if s.config.BaotaURL != "" && s.config.BaotaKey != "" && user.BaotaSiteID != nil {
		domains, err := s.baota.GetDomainList(*user.BaotaSiteID)
		if err == nil && len(domains) > 0 {
			// 过滤掉临时域名，找到第一个真实域名
			var realDomains []baota.DomainListItem
			for _, domain := range domains {
				if !strings.HasSuffix(domain.Name, ".temp.temp") {
					realDomains = append(realDomains, domain)
				}
			}

			if len(realDomains) > 0 {
				// 使用第一个真实域名作为当前域名
				currentDomain = realDomains[0].Name
				domainCount = len(realDomains) // 获取实际域名数量（不包括临时域名）

				// 如果域名发生了变化，更新数据库
				if currentDomain != user.Domain {
					user.Domain = currentDomain
					s.db.Save(&user)
				}
			} else {
				// 如果没有真实域名，域名数量为0
				domainCount = 0
			}
		} else {
			// 如果获取失败，域名数量为0
			domainCount = 0
		}

		// 获取站点空间用量
		if siteSize, err := s.baota.GetSiteSize(user.SitePath); err == nil {
			// 将字节转换为MB，PHP项目使用 size/(1024*1000)，保留4位小数
			webSpaceUsed = math.Round((siteSize.Size/(1024*1000))*10000) / 10000
		} else {
			// 如果获取失败，使用数据库中的值
			webSpaceUsed = user.WebSpaceUsed
		}

		// 获取数据库空间用量
		if user.DatabaseName != nil {
			if dbSize, err := s.baota.GetDatabaseSize(*user.DatabaseName); err == nil {
				// 解析数据库大小字符串并转换为MB，保留4位小数
				dbSpaceUsed = math.Round(baota.ParseDatabaseSize(dbSize.DataSize)*10000) / 10000
			} else {
				// 如果获取失败，使用数据库中的值
				dbSpaceUsed = user.DBSpaceUsed
			}
		} else {
			dbSpaceUsed = user.DBSpaceUsed
		}

		// 更新数据库中的用量数据
		if webSpaceUsed != user.WebSpaceUsed || dbSpaceUsed != user.DBSpaceUsed {
			user.WebSpaceUsed = webSpaceUsed
			user.DBSpaceUsed = dbSpaceUsed
			s.db.Save(&user)
		}
	} else {
		// 如果没有配置宝塔API，域名数量为0
		webSpaceUsed = user.WebSpaceUsed
		dbSpaceUsed = user.DBSpaceUsed
		domainCount = 0 // 没有真实域名
	}

	stats := &models.UserStats{
		WebSpaceUsed:  webSpaceUsed, // 使用从宝塔获取的实际用量
		WebSpaceLimit: user.WebSpaceLimit,
		DBSpaceUsed:   dbSpaceUsed, // 使用从宝塔获取的实际用量
		DBSpaceLimit:  user.DBSpaceLimit,
		DomainLimit:   user.DomainLimit, // 域名数量限制
		DomainCount:   domainCount,      // 当前域名数量
		Domain:        currentDomain,    // 使用从宝塔获取的最新域名
		SitePath:      user.SitePath,
		DatabaseName:  user.DatabaseName,
		DatabaseUser:  user.DatabaseUser,
		DatabasePass:  user.DatabasePass,
		DatabaseHost:  s.config.BaotaHost, // 使用当前配置的BAOTA_HOST
		FTPUser:       user.FTPUser,
		FTPPass:       user.FTPPass,
		FTPHost:       s.config.BaotaHost, // 使用当前配置的BAOTA_HOST
		BaotaSiteID:   user.BaotaSiteID,
	}

	return stats, nil
}

// 添加域名
func (s *UserService) AddDomain(username string, req *models.AddDomainRequest) error {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %w", err)
	}

	if user.BaotaSiteID == nil {
		return errors.New("baota site ID not found")
	}

	// 检查域名数量限制
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		// 获取当前域名列表
		domains, err := s.baota.GetDomainList(*user.BaotaSiteID)
		if err != nil {
			return fmt.Errorf("failed to get current domain list: %w", err)
		}

		// 过滤掉临时域名，只统计真实域名数量
		var realDomainCount int
		for _, domain := range domains {
			if !strings.HasSuffix(domain.Name, ".temp.temp") {
				realDomainCount++
			}
		}

		// 检查是否超过限制（如果不删除默认域名，需要检查添加后的数量）
		if !req.DeleteDefault && realDomainCount >= user.DomainLimit {
			return fmt.Errorf("domain limit exceeded: current %d, limit %d", realDomainCount, user.DomainLimit)
		}

		// 调用宝塔API添加域名
		addReq := &baota.AddDomainRequest{
			Domain:  req.Domain,
			Webname: user.Webname, // 使用存储的宝塔项目名称（标识符）
			ID:      *user.BaotaSiteID,
		}

		resp, err := s.baota.AddDomain(addReq)
		if err != nil {
			return fmt.Errorf("failed to add domain in Baota panel: %w", err)
		}

		// 检查添加结果
		if len(resp.Domains) == 0 {
			return errors.New("failed to add domain: no response from Baota panel")
		}
		if !resp.Domains[0].Status {
			return errors.New("failed to add domain: " + resp.Domains[0].Msg)
		}

		// 如果需要删除默认域名
		if req.DeleteDefault {
			delReq := &baota.DeleteDomainRequest{
				Domain:  user.Domain,
				Webname: user.Webname, // 使用存储的宝塔项目名称
				ID:      *user.BaotaSiteID,
				Port:    "80",
			}

			_, err := s.baota.DeleteDomain(delReq)
			if err != nil {
				return fmt.Errorf("failed to delete default domain: %w", err)
			}

			// 更新用户的主域名
			user.Domain = req.Domain
			if err := s.db.Save(&user).Error; err != nil {
				return fmt.Errorf("failed to update user domain: %w", err)
			}
		}
	}

	return nil
}

// 删除域名
func (s *UserService) DeleteDomain(username, domain string) error {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %w", err)
	}

	if user.BaotaSiteID == nil {
		return errors.New("baota site ID not found")
	}

	// 调用宝塔API删除域名（不检查是否为主域名，直接删除）
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		delReq := &baota.DeleteDomainRequest{
			Domain:  domain,
			Webname: user.Webname, // 使用存储的宝塔项目名称
			ID:      *user.BaotaSiteID,
			Port:    "80",
		}

		resp, err := s.baota.DeleteDomain(delReq)
		if err != nil {
			return fmt.Errorf("failed to delete domain in Baota panel: %w", err)
		}

		if !resp.Status {
			return errors.New("failed to delete domain: " + resp.Msg)
		}

		// 如果删除的是当前的主域名，需要更新用户的主域名
		if domain == user.Domain {
			// 获取剩余的域名列表
			domains, err := s.baota.GetDomainList(*user.BaotaSiteID)
			if err == nil && len(domains) > 0 {
				// 使用第一个剩余域名作为新的主域名
				user.Domain = domains[0].Name
				s.db.Save(&user)
			}
		}
	}

	return nil
}

// 获取域名列表
func (s *UserService) GetDomains(username string) ([]models.DomainInfo, error) {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("database error: %w", err)
	}

	var domains []models.DomainInfo

	// 如果配置了宝塔API，从宝塔获取真实域名列表
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" && user.BaotaSiteID != nil {
		baotaDomains, err := s.baota.GetDomainList(*user.BaotaSiteID)
		if err != nil {
			// 如果获取失败，返回空列表（不显示临时域名）
			return []models.DomainInfo{}, nil
		} else {
			// 转换宝塔域名数据为我们的格式，过滤掉临时域名
			for _, bd := range baotaDomains {
				// 跳过临时域名（以.temp.temp结尾的域名）
				if strings.HasSuffix(bd.Name, ".temp.temp") {
					continue
				}
				isDefault := bd.Name == user.Domain
				domains = append(domains, models.DomainInfo{
					Name:      bd.Name,
					Status:    true, // 宝塔返回的域名都是正常状态
					IsDefault: isDefault,
					AddedAt:   bd.AddTime,
				})
			}
		}
	} else {
		// 如果没有配置宝塔API，返回空列表（不显示临时域名）
		return []models.DomainInfo{}, nil
	}

	return domains, nil
}

// 修改密码
func (s *UserService) ChangePassword(username string, req *models.ChangePasswordRequest) error {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %w", err)
	}

	// 验证当前密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.CurrentPassword)); err != nil {
		return errors.New("current password is incorrect")
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	// 更新密码
	user.Password = string(hashedPassword)
	if err := s.db.Save(&user).Error; err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}

// 生成随机字符串
func generateRandomString(length int) string {
	bytes := make([]byte, length/2)
	if _, err := rand.Read(bytes); err != nil {
		// 如果随机数生成失败，使用时间戳作为后备
		return fmt.Sprintf("user%d", time.Now().Unix())
	}
	return hex.EncodeToString(bytes)[:length]
}

// 密码哈希
func hashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

// 获取文件列表
func (s *UserService) GetFileList(username, path string, page, limit int) (*baota.GetDirectoryResponse, error) {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("database error: %w", err)
	}

	// 构建完整路径
	var fullPath string
	if path == "" || path == "/" {
		// 根目录情况，使用用户的站点路径
		fullPath = user.SitePath
	} else {
		// 子目录情况，拼接用户站点路径和请求路径
		fullPath = user.SitePath + "/" + path
	}

	// 调用宝塔API获取文件列表
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		req := &baota.GetDirectoryRequest{
			Path:        fullPath,
			Page:        page,
			ShowRow:     limit,
			Search:      "",
			IsOperating: "true",
		}

		resp, err := s.baota.GetDirectory(req)
		if err != nil {
			return nil, fmt.Errorf("failed to get file list from Baota panel: %w", err)
		}

		return resp, nil
	}

	return nil, errors.New("baota API not configured")
}

// 获取文件内容
func (s *UserService) GetFileContent(username, filePath string) (*baota.GetFileContentResponse, error) {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("database error: %w", err)
	}

	// 构建完整路径
	fullPath := user.SitePath + "/" + filePath

	// 调用宝塔API获取文件内容
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		req := &baota.GetFileContentRequest{
			Path: fullPath,
		}

		resp, err := s.baota.GetFileContent(req)
		if err != nil {
			return nil, fmt.Errorf("failed to get file content from Baota panel: %w", err)
		}

		return resp, nil
	}

	return nil, errors.New("baota API not configured")
}

// 保存文件内容
func (s *UserService) SaveFileContent(username, filePath, content string) error {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %w", err)
	}

	// 构建完整路径
	fullPath := user.SitePath + "/" + filePath

	// 调用宝塔API保存文件内容
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		// 先获取文件当前状态，获取最新的修改时间
		var stMtime string = "0"
		if fileInfo, err := s.baota.GetFileContent(&baota.GetFileContentRequest{Path: fullPath}); err == nil {
			stMtime = fileInfo.StMtime
		}

		req := &baota.SaveFileRequest{
			Path:     fullPath,
			Data:     content,
			Encoding: "utf-8",
			StMtime:  stMtime, // 使用当前文件的修改时间
			Force:    "1",     // 强制保存，避免冲突
		}

		resp, err := s.baota.SaveFile(req)
		if err != nil {
			return fmt.Errorf("failed to save file to Baota panel: %w", err)
		}

		if !resp.Status {
			return errors.New("failed to save file: " + resp.Msg)
		}

		return nil
	}

	return errors.New("baota API not configured")
}

// 创建文件
func (s *UserService) CreateFile(username, filePath string) error {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %w", err)
	}

	// 构建完整路径
	fullPath := user.SitePath + "/" + filePath

	// 调用宝塔API创建文件
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		req := &baota.CreateFileRequest{
			Path: fullPath,
		}

		resp, err := s.baota.CreateFile(req)
		if err != nil {
			return fmt.Errorf("failed to create file in Baota panel: %w", err)
		}

		if !resp.Status {
			return errors.New("failed to create file: " + resp.Msg)
		}

		return nil
	}

	return errors.New("baota API not configured")
}

// 创建文件夹
func (s *UserService) CreateFolder(username, folderPath string) error {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %w", err)
	}

	// 构建完整路径
	fullPath := user.SitePath + "/" + folderPath

	// 调用宝塔API创建文件夹
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		req := &baota.CreateFolderRequest{
			Path: fullPath,
		}

		resp, err := s.baota.CreateFolder(req)
		if err != nil {
			return fmt.Errorf("failed to create folder in Baota panel: %w", err)
		}

		if !resp.Status {
			return errors.New("failed to create folder: " + resp.Msg)
		}

		return nil
	}

	return errors.New("baota API not configured")
}

// 删除文件
func (s *UserService) DeleteFile(username, filePath string) error {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %w", err)
	}

	// 构建完整路径
	fullPath := user.SitePath + "/" + filePath

	// 调用宝塔API删除文件
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		req := &baota.DeleteFileRequest{
			Path: fullPath,
		}

		resp, err := s.baota.DeleteFile(req)
		if err != nil {
			return fmt.Errorf("failed to delete file in Baota panel: %w", err)
		}

		if !resp.Status {
			return errors.New("failed to delete file: " + resp.Msg)
		}

		return nil
	}

	return errors.New("baota API not configured")
}

// 重命名文件
func (s *UserService) RenameFile(username, oldPath, newPath string) error {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %w", err)
	}

	// 构建完整路径
	fullOldPath := user.SitePath + "/" + oldPath
	fullNewPath := user.SitePath + "/" + newPath

	// 调用宝塔API重命名文件
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		req := &baota.RenameFileRequest{
			OldName: fullOldPath,
			NewName: fullNewPath,
			Rename:  "true",
		}

		resp, err := s.baota.RenameFile(req)
		if err != nil {
			return fmt.Errorf("failed to rename file in Baota panel: %w", err)
		}

		if !resp.Status {
			return errors.New("failed to rename file: " + resp.Msg)
		}

		return nil
	}

	return errors.New("baota API not configured")
}

// 复制文件
func (s *UserService) CopyFile(username, sourcePath, targetPath string) error {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %w", err)
	}

	// 构建完整路径
	fullSourcePath := user.SitePath + "/" + sourcePath
	fullTargetPath := user.SitePath + "/" + targetPath

	// 调用宝塔API复制文件
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		req := &baota.CopyFileRequest{
			SourcePath: fullSourcePath,
			TargetPath: fullTargetPath,
		}

		resp, err := s.baota.CopyFile(req)
		if err != nil {
			return fmt.Errorf("failed to copy file in Baota panel: %w", err)
		}

		if !resp.Status {
			return errors.New("failed to copy file: " + resp.Msg)
		}

		return nil
	}

	return errors.New("baota API not configured")
}

// 移动文件
func (s *UserService) MoveFile(username, sourcePath, targetPath string) error {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %w", err)
	}

	// 构建完整路径
	fullSourcePath := user.SitePath + "/" + sourcePath
	fullTargetPath := user.SitePath + "/" + targetPath

	// 调用宝塔API移动文件
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		req := &baota.MoveFileRequest{
			SourcePath: fullSourcePath,
			TargetPath: fullTargetPath,
		}

		resp, err := s.baota.MoveFile(req)
		if err != nil {
			return fmt.Errorf("failed to move file in Baota panel: %w", err)
		}

		if !resp.Status {
			return errors.New("failed to move file: " + resp.Msg)
		}

		return nil
	}

	return errors.New("baota API not configured")
}

// 检查文件上传状态（断点续传）
func (s *UserService) CheckUploadFile(username, filePath, fileName string, fileSize int64) (int64, error) {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return 0, errors.New("user not found")
		}
		return 0, fmt.Errorf("database error: %w", err)
	}

	// 构建完整路径
	fullPath := user.SitePath + "/" + filePath
	tempFileName := fmt.Sprintf("%s/%s.%d.upload.tmp", fullPath, fileName, fileSize)

	// 调用宝塔API检查文件
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		req := &baota.CheckUploadFileRequest{
			Filename: tempFileName,
		}

		resp, err := s.baota.CheckUploadFile(req)
		if err != nil {
			return 0, fmt.Errorf("failed to check upload file in Baota panel: %w", err)
		}

		if resp.Status {
			return resp.Msg.Size, nil
		}
		return 0, nil
	}

	return 0, errors.New("baota API not configured")
}

// 分片上传文件
func (s *UserService) ChunkUploadFile(username, filePath, fileName string, fileSize, start int64, fileData []byte) (interface{}, error) {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("database error: %w", err)
	}

	// 构建完整路径
	fullPath := user.SitePath + "/" + filePath

	// 调用宝塔API上传文件分片
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		req := &baota.ChunkUploadRequest{
			Path:  fullPath,
			Name:  fileName,
			Size:  fileSize,
			Start: start,
		}

		resp, err := s.baota.ChunkUploadFile(req, fileData)
		if err != nil {
			return nil, fmt.Errorf("failed to upload file chunk to Baota panel: %w", err)
		}

		return resp, nil
	}

	return nil, errors.New("baota API not configured")
}

// 简单文件上传（小文件）
func (s *UserService) UploadFile(username, filePath, fileName string, fileData []byte) error {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %w", err)
	}

	// 构建完整路径
	fullPath := user.SitePath + "/" + filePath

	// 调用宝塔API上传文件
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		req := &baota.UploadFileRequest{
			Path:     fullPath,
			Encoding: "utf-8",
		}

		resp, err := s.baota.UploadFile(req, fileData, fileName)
		if err != nil {
			return fmt.Errorf("failed to upload file to Baota panel: %w", err)
		}

		if !resp.Status {
			return errors.New("failed to upload file: " + resp.Msg)
		}

		return nil
	}

	return errors.New("baota API not configured")
}

// 获取运行目录
func (s *UserService) GetRunPath(username string) (*baota.GetRunPathResponse, error) {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("database error: %w", err)
	}

	// 调用宝塔API获取运行目录
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		if user.BaotaSiteID == nil {
			return nil, errors.New("baota site ID not found")
		}

		req := &baota.GetRunPathRequest{
			ID:   *user.BaotaSiteID,
			Path: user.SitePath,
		}

		resp, err := s.baota.GetRunPath(req)
		if err != nil {
			return nil, fmt.Errorf("failed to get run path: %w", err)
		}

		return resp, nil
	}

	return nil, errors.New("Baota API not configured")
}

// 设置运行目录
func (s *UserService) SetRunPath(username, runPath string) error {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %w", err)
	}

	// 调用宝塔API设置运行目录
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		if user.BaotaSiteID == nil {
			return errors.New("baota site ID not found")
		}

		req := &baota.SetRunPathRequest{
			ID:      *user.BaotaSiteID,
			RunPath: runPath,
		}

		resp, err := s.baota.SetRunPath(req)
		if err != nil {
			return fmt.Errorf("failed to set run path: %w", err)
		}

		if !resp.Status {
			return fmt.Errorf("failed to set run path: %s", resp.Msg)
		}
	}

	return nil
}

// 获取默认文档
func (s *UserService) GetIndex(username string) (string, error) {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", errors.New("user not found")
		}
		return "", fmt.Errorf("database error: %w", err)
	}

	// 调用宝塔API获取默认文档
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		if user.BaotaSiteID == nil {
			return "", errors.New("baota site ID not found")
		}

		req := &baota.GetIndexRequest{
			ID: *user.BaotaSiteID,
		}

		indexList, err := s.baota.GetIndex(req)
		if err != nil {
			return "", fmt.Errorf("failed to get index: %w", err)
		}

		return indexList, nil
	}

	return "", errors.New("Baota API not configured")
}

// 设置默认文档
func (s *UserService) SetIndex(username, index string) error {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %w", err)
	}

	// 调用宝塔API设置默认文档
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		if user.BaotaSiteID == nil {
			return errors.New("baota site ID not found")
		}

		req := &baota.SetIndexRequest{
			ID:    *user.BaotaSiteID,
			Index: index,
		}

		resp, err := s.baota.SetIndex(req)
		if err != nil {
			return fmt.Errorf("failed to set index: %w", err)
		}

		if !resp.Status {
			return fmt.Errorf("failed to set index: %s", resp.Msg)
		}
	}

	return nil
}

// 验证SSL证书
func (s *UserService) VerifyCertificate(key, cert string) (*baota.VerifyCertificateResponse, error) {
	// 调用宝塔API验证证书
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		req := &baota.VerifyCertificateRequest{
			Key:  key,
			Cert: cert,
		}

		resp, err := s.baota.VerifyCertificate(req)
		if err != nil {
			return nil, fmt.Errorf("failed to verify certificate: %w", err)
		}

		return resp, nil
	}

	return nil, errors.New("Baota API not configured")
}

// 设置SSL证书
func (s *UserService) SetSSL(username string, certType int, key, csr string) error {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %w", err)
	}

	// 调用宝塔API设置SSL证书
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		req := &baota.SetSSLRequest{
			Type:     certType,
			SiteName: user.Webname,
			Key:      key,
			Csr:      csr,
		}

		resp, err := s.baota.SetSSL(req)
		if err != nil {
			return fmt.Errorf("failed to set SSL: %w", err)
		}

		if !resp.Status {
			return fmt.Errorf("failed to set SSL: %s", resp.Msg)
		}
	}

	return nil
}

// 获取SSL证书
func (s *UserService) GetSSL(username string) (*baota.GetSSLResponse, error) {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("database error: %w", err)
	}

	// 调用宝塔API获取SSL证书
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		req := &baota.GetSSLRequest{
			SiteName: user.Webname,
		}

		resp, err := s.baota.GetSSL(req)
		if err != nil {
			return nil, fmt.Errorf("failed to get SSL: %w", err)
		}

		return resp, nil
	}

	return nil, errors.New("Baota API not configured")
}

// 开启强制HTTPS
func (s *UserService) EnableHttpsRedirect(username string) error {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %w", err)
	}

	// 调用宝塔API开启强制HTTPS
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		req := &baota.HttpToHttpsRequest{
			SiteName: user.Webname,
		}

		resp, err := s.baota.HttpToHttps(req)
		if err != nil {
			return fmt.Errorf("failed to enable HTTPS redirect: %w", err)
		}

		if !resp.Status {
			return fmt.Errorf("failed to enable HTTPS redirect: %s", resp.Msg)
		}

		return nil
	}

	return errors.New("Baota API not configured")
}

// 关闭强制HTTPS
func (s *UserService) DisableHttpsRedirect(username string) error {
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %w", err)
	}

	// 调用宝塔API关闭强制HTTPS
	if s.config.BaotaURL != "" && s.config.BaotaKey != "" {
		req := &baota.CloseToHttpsRequest{
			SiteName: user.Webname,
		}

		resp, err := s.baota.CloseToHttps(req)
		if err != nil {
			return fmt.Errorf("failed to disable HTTPS redirect: %w", err)
		}

		if !resp.Status {
			return fmt.Errorf("failed to disable HTTPS redirect: %s", resp.Msg)
		}

		return nil
	}

	return errors.New("Baota API not configured")
}
