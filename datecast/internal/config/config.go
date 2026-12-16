package config

import (
	"flag"
	"log"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Config struct {
	Env         string            `yaml:"env" env-default:"local"`
	RedisDB     RedisDBConfig     `yaml:"redis"`
	GormDB      GormDBConfig      `yaml:"gorm"`
	HTTP_Server HTTP_ServerConfig `yaml:"http_server"`
	Auth        AuthConfig        `yaml:"auth"`
}

type RedisDBConfig struct {
	Addr        string `yaml:"addr" env:"REDIS_ADDR"`
	Password    string `yaml:"password" env:"REDIS_PASSWORD"`
	User        string `yaml:"user" env:"REDIS_USER"`
	DB          int    `yaml:"db" env:"REDIS_DB" env-default:"0"`
	MaxRetries  int    `yaml:"max_retries" env-default:"5"`
	DialTimeout int    `yaml:"dial_timeout" env-default:"10"`
	Timeout     int    `yaml:"timeout" env-default:"5"`
	Protocol    int    `yaml:"protocol" env-default:"2"`
}

type GormDBConfig struct {
	DBTitle  string `yaml:"db_title" env:"GORM_DB_NAME"`
	Addr     string `yaml:"addr" env:"GORM_ADDR"`
	Port     string `yaml:"port" env:"GORM_PORT"`
	Password string `yaml:"password" env:"GORM_PASSWORD"`
	User     string `yaml:"user" env:"GORM_USER"`
	DB       string `yaml:"db" env:"GORM_DB"`
}

type HTTP_ServerConfig struct {
	Address      string        `yaml:"address" env-required:"true"`
	Timeout      time.Duration `yaml:"timeout" env-default:"4s"`
	Idle_Timeout time.Duration `yaml:"idle_timeout" env-default:"60s"`
	User         string        `yaml:"user" env-required:"true"`
	Password     string        `yaml:"password" env-required:"true"`
}

type AuthConfig struct {
	JWTSecretKey    []byte        `yaml:"-"`
	AccessTokenTTL  time.Duration `yaml:"access_token_ttl" env:"ACCESS_TOKEN_TTL"`
	RefreshTokenTTL time.Duration `yaml:"refresh_token_ttl" env:"REFRESH_TOKEN_TTL"`
}

func MustLoad() *Config {
	// Container environments can supply configuration without an .env file.
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Fatalf("failed to load .env: %v", err)
	}

	path := fetchConfigPath()
	if path == "" {
		log.Fatal("config is empty")
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		log.Fatalf("config is doesn't exist: %s", path)
	}

	var cfg Config

	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		log.Fatalf("failed to read config: %s", err)
	}

	if cfg.Auth.JWTSecretKey == nil {
		cfg.Auth.JWTSecretKey = []byte(os.Getenv("JWT_SECRET_KEY"))
	}

	return &cfg
}

func fetchConfigPath() string {
	var res string

	flag.StringVar(&res, "config", "", "Path to the config file")
	flag.Parse()

	if res == "" {
		res = os.Getenv("CONFIG_PATH")
	}

	return res
}
