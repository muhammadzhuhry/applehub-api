package config

import (
	"github.com/spf13/viper"
)

type App struct {
	AppPort string `json:"app_port"`
	AppEnv  string `json:"app_env"`
}

type JWT struct {
	Secret         string `json:"secret"`
	Issuer         string `json:"issuer"`
	ExpiresMinutes int    `json:"expires_minutes"`
}

type SqlDB struct {
	Host           string `json:"host"`
	Port           string `json:"port"`
	User           string `json:"user"`
	Password       string `json:"password"`
	DBName         string `json:"db_name"`
	DBMaxOpenConns int    `json:"db_max_open_conns"`
	DBMaxIdleConns int    `json:"db_max_idle_conns"`
}

type Redis struct {
	Host string `json:"host"`
	Port string `json:"port"`
}

type Config struct {
	App   App   `json:"app"`
	JWT   JWT   `json:"jwt"`
	SqlDB SqlDB `json:"sql_db"`
	Redis Redis `json:"redis"`
}

func NewConfig() *Config {
	return &Config{
		App: App{
			AppPort: viper.GetString("APP_PORT"),
			AppEnv:  viper.GetString("APP_ENV"),
		},
		JWT: JWT{
			Secret:         viper.GetString("JWT_SECRET"),
			Issuer:         viper.GetString("JWT_ISSUER"),
			ExpiresMinutes: viper.GetInt("JWT_EXPIRES_MINUTES"),
		},
		SqlDB: SqlDB{
			Host:           viper.GetString("DATABASE_HOST"),
			Port:           viper.GetString("DATABASE_PORT"),
			User:           viper.GetString("DATABASE_USER"),
			Password:       viper.GetString("DATABASE_PASSWORD"),
			DBName:         viper.GetString("DATABASE_NAME"),
			DBMaxOpenConns: viper.GetInt("DATABASE_MAX_OPEN_CONNS"),
			DBMaxIdleConns: viper.GetInt("DATABASE_MAX_IDLE_CONNS"),
		},
		Redis: Redis{
			Host: viper.GetString("REDIS_HOST"),
			Port: viper.GetString("REDIS_PORT"),
		},
	}
}
