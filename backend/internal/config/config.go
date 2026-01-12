package config

import (
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Config struct {
	Port          string
	DBHost        string
	DBPort        string
	DBUser        string
	DBPass        string
	DBName        string
	BaotaURL      string
	BaotaKey      string
	BaotaHost     string // 宝塔主机地址
	BaotaRootPath string // 宝塔根路径
	AdminToken    string // 管理员API Token
}

func Load() *Config {
	return &Config{
		Port:          getEnv("PORT", "8080"),
		DBHost:        getEnv("DB_HOST", "localhost"),
		DBPort:        getEnv("DB_PORT", "3306"),
		DBUser:        getEnv("DB_USER", "root"),
		DBPass:        getEnv("DB_PASS", ""),
		DBName:        getEnv("DB_NAME", "virtual_host_panel"),
		BaotaURL:      getEnv("BAOTA_URL", ""),
		BaotaKey:      getEnv("BAOTA_KEY", ""),
		BaotaHost:     getEnv("BAOTA_HOST", "localhost"),
		BaotaRootPath: getEnv("BAOTA_ROOT_PATH", "/www/wwwroot"),
		AdminToken:    getEnv("ADMIN_TOKEN", ""),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func InitDB(cfg *Config) *gorm.DB {
	dsn := cfg.DBUser + ":" + cfg.DBPass + "@tcp(" + cfg.DBHost + ":" + cfg.DBPort + ")/" + cfg.DBName + "?charset=utf8mb4&parseTime=True&loc=Local"

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to database: " + err.Error())
	}

	return db
}
