package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID            uint    `json:"id" gorm:"primaryKey"`
	Username      string  `json:"username" gorm:"unique;not null"`
	Password      string  `json:"-" gorm:"not null"`
	WebSpaceLimit float64 `json:"web_space_limit" gorm:"default:10240"` // MB (10GB)
	DBSpaceLimit  float64 `json:"db_space_limit" gorm:"default:5120"`   // MB (5GB)
	WebSpaceUsed  float64 `json:"web_space_used" gorm:"default:0"`      // MB
	DBSpaceUsed   float64 `json:"db_space_used" gorm:"default:0"`       // MB
	DomainLimit   int     `json:"domain_limit" gorm:"default:5"`        // 域名数量限制
	Status        string  `json:"status" gorm:"default:'active'"`
	// 宝塔相关信息
	BaotaSiteID  *int           `json:"baota_site_id"`
	Webname      string         `json:"webname"` // 宝塔项目名称（标识符）
	Domain       string         `json:"domain"`
	SitePath     string         `json:"site_path"`
	DatabaseName *string        `json:"database_name"`
	DatabaseUser *string        `json:"database_user"`
	DatabasePass *string        `json:"database_pass"`
	DatabaseHost string         `json:"database_host" gorm:"default:'localhost'"`
	FTPUser      *string        `json:"ftp_user"`
	FTPPass      *string        `json:"ftp_pass"`
	FTPHost      string         `json:"ftp_host" gorm:"default:'localhost'"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

type CreateUserRequest struct {
	WebSpaceLimit float64 `json:"web_space_limit"`
	DBSpaceLimit  float64 `json:"db_space_limit"`
	DomainLimit   int     `json:"domain_limit"` // 域名数量限制
}

type CreateUserResponse struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type UserStats struct {
	WebSpaceUsed  float64 `json:"web_space_used"`
	WebSpaceLimit float64 `json:"web_space_limit"`
	DBSpaceUsed   float64 `json:"db_space_used"`
	DBSpaceLimit  float64 `json:"db_space_limit"`
	DomainLimit   int     `json:"domain_limit"` // 域名数量限制
	DomainCount   int     `json:"domain_count"` // 当前域名数量
	// 宝塔相关信息
	Domain       string  `json:"domain"`
	SitePath     string  `json:"site_path"`
	DatabaseName *string `json:"database_name"`
	DatabaseUser *string `json:"database_user"`
	DatabasePass *string `json:"database_pass"`
	DatabaseHost string  `json:"database_host"`
	FTPUser      *string `json:"ftp_user"`
	FTPPass      *string `json:"ftp_pass"`
	FTPHost      string  `json:"ftp_host"`
	BaotaSiteID  *int    `json:"baota_site_id"`
}

type AddDomainRequest struct {
	Domain        string `json:"domain"`
	DeleteDefault bool   `json:"delete_default"`
}

type DomainInfo struct {
	Name      string `json:"name"`
	Status    bool   `json:"status"`
	IsDefault bool   `json:"is_default"`
	AddedAt   string `json:"added_at"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}
