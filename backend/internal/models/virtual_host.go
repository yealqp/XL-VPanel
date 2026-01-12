package models

import (
	"time"

	"gorm.io/gorm"
)

type VirtualHost struct {
	ID            uint           `json:"id" gorm:"primaryKey"`
	Domain        string         `json:"domain" gorm:"unique;not null"`
	Path          string         `json:"path" gorm:"not null"`
	PHPVersion    string         `json:"php_version" gorm:"default:'8.1'"`
	WebSpaceUsed  float64        `json:"web_space_used" gorm:"default:0"`      // MB
	WebSpaceLimit float64        `json:"web_space_limit" gorm:"default:10240"` // MB (10GB)
	DBSpaceUsed   float64        `json:"db_space_used" gorm:"default:0"`       // MB
	DBSpaceLimit  float64        `json:"db_space_limit" gorm:"default:5120"`   // MB (5GB)
	Status        string         `json:"status" gorm:"default:'active'"`
	BaotaSiteID   *int           `json:"baota_site_id"`
	DatabaseName  *string        `json:"database_name"`
	DatabaseUser  *string        `json:"database_user"`
	DatabasePass  *string        `json:"database_pass"`
	FTPUser       *string        `json:"ftp_user"`
	FTPPass       *string        `json:"ftp_pass"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
}

type Config struct {
	ID                   uint      `json:"id" gorm:"primaryKey"`
	BaotaURL             string    `json:"baota_url"`
	BaotaKey             string    `json:"baota_key"`
	DefaultWebSpaceLimit float64   `json:"default_web_space_limit" gorm:"default:10240"` // MB (10GB)
	DefaultDBSpaceLimit  float64   `json:"default_db_space_limit" gorm:"default:5120"`   // MB (5GB)
	DefaultPHPVersion    string    `json:"default_php_version" gorm:"default:'8.1'"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type Stats struct {
	TotalHosts    int64   `json:"total_hosts"`
	ActiveHosts   int64   `json:"active_hosts"`
	TotalWebSpace float64 `json:"total_web_space"`
	TotalDBSpace  float64 `json:"total_db_space"`
	UsedWebSpace  float64 `json:"used_web_space"`
	UsedDBSpace   float64 `json:"used_db_space"`
}
