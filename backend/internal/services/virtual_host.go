package services

import (
	"errors"
	"fmt"
	"math/rand"
	"time"
	"virtual-host-panel/internal/config"
	"virtual-host-panel/internal/models"
	"virtual-host-panel/pkg/baota"

	"gorm.io/gorm"
)

type VirtualHostService struct {
	db     *gorm.DB
	config *config.Config
	baota  *baota.Client
}

func NewVirtualHostService(db *gorm.DB, cfg *config.Config) *VirtualHostService {
	return &VirtualHostService{
		db:     db,
		config: cfg,
		baota:  baota.NewClient(cfg.BaotaURL, cfg.BaotaKey),
	}
}

func (s *VirtualHostService) CreateVirtualHost(domain, path, phpVersion string,
	webSpaceLimit, dbSpaceLimit float64, createDB, createFTP bool) (*models.VirtualHost, error) {

	// 检查域名是否已存在
	var existingHost models.VirtualHost
	if err := s.db.Where("domain = ?", domain).First(&existingHost).Error; err == nil {
		return nil, errors.New("domain already exists")
	}

	// 创建宝塔站点
	addDNSRecord := false
	ftp := createFTP
	need404 := "0"
	needIndex := "0"

	siteReq := &baota.CreateSiteRequest{
		AddDNSRecord: &addDNSRecord,
		Codeing:      "utf8mb4",
		FTP:          &ftp,
		Need404:      &need404,
		NeedIndex:    &needIndex,
		Path:         path,
		Port:         "80",
		PS:           "Created by Virtual Host Panel",
		SQL:          "MySQL",
		Type:         "PHP",
		TypeID:       "0",
		Version:      phpVersion,
		Webname:      domain,
	}

	// 如果需要创建数据库，设置数据库相关参数
	if createDB {
		dbUser := generateDBUsername()
		dbPass := generateDBPassword()
		siteReq.Datauser = &dbUser
		siteReq.Datapassword = &dbPass
	}

	// 如果需要创建FTP，设置FTP相关参数
	if createFTP {
		ftpUser := generateFTPUsername()
		ftpPass := generateFTPPassword()
		siteReq.FTPUsername = &ftpUser
		siteReq.FTPPassword = &ftpPass
	}

	siteResp, err := s.baota.CreateSite(siteReq)
	if err != nil {
		return nil, errors.New("failed to create site in Baota panel: " + err.Error())
	}

	// 创建数据库记录
	host := &models.VirtualHost{
		Domain:        domain,
		Path:          path,
		PHPVersion:    phpVersion,
		WebSpaceLimit: webSpaceLimit,
		DBSpaceLimit:  dbSpaceLimit,
		Status:        "active",
	}

	if siteResp.SiteID != nil {
		siteID := int(*siteResp.SiteID)
		host.BaotaSiteID = &siteID
	}

	if siteResp.DatabaseName != nil {
		host.DatabaseName = siteResp.DatabaseName
	}
	if siteResp.DatabaseUser != nil {
		host.DatabaseUser = siteResp.DatabaseUser
	}
	if siteResp.DatabasePass != nil {
		host.DatabasePass = siteResp.DatabasePass
	}
	if siteResp.FTPUser != nil {
		host.FTPUser = siteResp.FTPUser
	}
	if siteResp.FTPPass != nil {
		host.FTPPass = siteResp.FTPPass
	}

	if err := s.db.Create(host).Error; err != nil {
		return nil, errors.New("failed to save host to database: " + err.Error())
	}

	return host, nil
}

func (s *VirtualHostService) DeleteVirtualHost(id uint) error {
	var host models.VirtualHost
	if err := s.db.First(&host, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.New("host not found")
		}
		return errors.New("failed to fetch host: " + err.Error())
	}

	// 这里可以添加删除宝塔站点的逻辑
	// if host.BaotaSiteID != nil {
	//     err := s.baota.DeleteSite(*host.BaotaSiteID)
	//     if err != nil {
	//         return errors.New("failed to delete site from Baota panel: " + err.Error())
	//     }
	// }

	if err := s.db.Delete(&host).Error; err != nil {
		return errors.New("failed to delete host from database: " + err.Error())
	}

	return nil
}

func (s *VirtualHostService) GetStats() (*models.Stats, error) {
	var stats models.Stats

	// 统计总主机数
	if err := s.db.Model(&models.VirtualHost{}).Count(&stats.TotalHosts).Error; err != nil {
		return nil, err
	}

	// 统计活跃主机数
	if err := s.db.Model(&models.VirtualHost{}).Where("status = ?", "active").Count(&stats.ActiveHosts).Error; err != nil {
		return nil, err
	}

	// 统计空间使用情况
	var webSpaceSum, dbSpaceSum, usedWebSpaceSum, usedDBSpaceSum float64

	s.db.Model(&models.VirtualHost{}).Select("COALESCE(SUM(web_space_limit), 0)").Scan(&webSpaceSum)
	s.db.Model(&models.VirtualHost{}).Select("COALESCE(SUM(db_space_limit), 0)").Scan(&dbSpaceSum)
	s.db.Model(&models.VirtualHost{}).Select("COALESCE(SUM(web_space_used), 0)").Scan(&usedWebSpaceSum)
	s.db.Model(&models.VirtualHost{}).Select("COALESCE(SUM(db_space_used), 0)").Scan(&usedDBSpaceSum)

	stats.TotalWebSpace = webSpaceSum
	stats.TotalDBSpace = dbSpaceSum
	stats.UsedWebSpace = usedWebSpaceSum
	stats.UsedDBSpace = usedDBSpaceSum

	return &stats, nil
}

// 生成数据库用户名
func generateDBUsername() string {
	return fmt.Sprintf("db_%d", time.Now().Unix())
}

// 生成数据库密码
func generateDBPassword() string {
	return generateRandomPassword(12)
}

// 生成FTP用户名
func generateFTPUsername() string {
	return fmt.Sprintf("ftp_%d", time.Now().Unix())
}

// 生成FTP密码
func generateFTPPassword() string {
	return generateRandomPassword(12)
}

// 生成随机密码
func generateRandomPassword(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}
