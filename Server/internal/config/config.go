package config

import (
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	DB       DBConfig       `mapstructure:"db"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Civitai  CivitaiConfig  `mapstructure:"civitai"`
	Upload   UploadConfig   `mapstructure:"upload"`
	SMTP     SMTPConfig     `mapstructure:"smtp"`
	Altcha   AltchaConfig   `mapstructure:"altcha"`
	Security SecurityConfig `mapstructure:"security"`
	LLM      LLMConfig      `mapstructure:"llm"`
	ComfyGPT ComfyGPTConfig `mapstructure:"comfygpt"`
}

type ServerConfig struct {
	Host        string `mapstructure:"host"`
	Port        int    `mapstructure:"port"`
	Mode        string `mapstructure:"mode"`
	AutoRestart bool   `mapstructure:"auto_restart"`
}

func (s ServerConfig) Addr() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

type DBConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	User         string `mapstructure:"user"`
	Password     string `mapstructure:"password"`
	DBName       string `mapstructure:"dbname"`
	Timezone     string `mapstructure:"timezone"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
}

func (d DBConfig) DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=%s",
		d.User, d.Password, d.Host, d.Port, d.DBName, url.QueryEscape(d.Timezone),
	)
}

type JWTConfig struct {
	Secret     string        `mapstructure:"secret"`
	AccessTTL  time.Duration `mapstructure:"access_ttl"`
	RefreshTTL time.Duration `mapstructure:"refresh_ttl"`
}

type CivitaiConfig struct {
	BaseURL          string        `mapstructure:"base_url"`
	Timeout          time.Duration `mapstructure:"timeout"`
	ProxyURL         string        `mapstructure:"proxy_url"`
	APIKey           string        `mapstructure:"api_key"`
	CacheTTL         time.Duration `mapstructure:"cache_ttl"`
	ImageCacheDir    string        `mapstructure:"image_cache_dir"`
	EnableProxy      bool          `mapstructure:"enable_proxy"`
	EnableCache      bool          `mapstructure:"enable_cache"`
	EnableImageCache bool          `mapstructure:"enable_image_cache"`
}

type UploadConfig struct {
	MaxSize     int64    `mapstructure:"max_size"`
	AllowedExts []string `mapstructure:"allowed_exts"`
	Dir         string   `mapstructure:"dir"`
	AvatarDir   string   `mapstructure:"avatar_dir"`
}

type SMTPConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	From     string `mapstructure:"from"`
	FromName string `mapstructure:"from_name"`
	SiteURL  string `mapstructure:"site_url"`
}

type AltchaConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	HMACSecret string `mapstructure:"hmac_secret"`
	Cost       int    `mapstructure:"cost"`
}

type SecurityConfig struct {
	RedirectEnabled bool   `mapstructure:"redirect_enabled"`
	RedirectURL     string `mapstructure:"redirect_url"`
}

type LLMConfig struct {
	BaseURL             string `mapstructure:"base_url"`
	APIKey              string `mapstructure:"api_key"`
	Model               string `mapstructure:"model"`
	Timeout             int    `mapstructure:"timeout"`
	SummaryModel        string `mapstructure:"summary_model"`
	SummaryPersonaFile  string `mapstructure:"summary_persona_file"`
	ComfyGPTModel       string `mapstructure:"comfygpt_model"`
	ComfyGPTPersonaFile string `mapstructure:"comfygpt_persona_file"`
}

type ComfyGPTConfig struct {
	EmbeddingBaseURL string `mapstructure:"embedding_base_url"`
	EmbeddingModel   string `mapstructure:"embedding_model"`
	EmbeddingAPIKey  string `mapstructure:"embedding_api_key"`
	EmbeddingTimeout int    `mapstructure:"embedding_timeout"`
}

func Load(path string) (*Config, error) {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	if key := os.Getenv("COMFYGPT_EMBEDDING_API_KEY"); key != "" {
		cfg.ComfyGPT.EmbeddingAPIKey = key
	}
	if key := os.Getenv("LLM_API_KEY"); key != "" {
		cfg.LLM.APIKey = key
	}

	return &cfg, nil
}
