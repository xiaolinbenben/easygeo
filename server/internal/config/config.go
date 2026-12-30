package config

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"fullstack-app-template/server/internal/alipay"
)

type Config struct {
	Addr             string
	SQLitePath       string
	EncryptionKey    string
	AlipayAppID      string
	AlipayPrivateKey string
	AlipayPublicKey  string
	AlipayGateway    string
	PublicBaseURL    string
}

func Load(addr string) (Config, error) {
	sqlitePath, err := SQLitePath()
	if err != nil {
		return Config{}, err
	}
	cfg := Config{
		Addr:             addr,
		SQLitePath:       sqlitePath,
		EncryptionKey:    os.Getenv("ENCRYPTION_KEY"),
		AlipayAppID:      os.Getenv("ALIPAY_APP_ID"),
		AlipayPrivateKey: os.Getenv("ALIPAY_PRIVATE_KEY"),
		AlipayPublicKey:  os.Getenv("ALIPAY_PUBLIC_KEY"),
		AlipayGateway:    os.Getenv("ALIPAY_GATEWAY"),
		PublicBaseURL:    os.Getenv("APP_PUBLIC_URL"),
	}
	if err := normalizeAlipay(&cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func normalizeAlipay(cfg *Config) error {
	cfg.AlipayAppID = strings.TrimSpace(cfg.AlipayAppID)
	cfg.AlipayPrivateKey = strings.TrimSpace(cfg.AlipayPrivateKey)
	cfg.AlipayPublicKey = strings.TrimSpace(cfg.AlipayPublicKey)
	cfg.AlipayGateway = strings.TrimSpace(cfg.AlipayGateway)
	cfg.PublicBaseURL = strings.TrimRight(strings.TrimSpace(cfg.PublicBaseURL), "/")

	filled := 0
	for _, value := range []string{cfg.AlipayAppID, cfg.AlipayPrivateKey, cfg.AlipayPublicKey, cfg.PublicBaseURL} {
		if value != "" {
			filled++
		}
	}
	if filled == 0 {
		cfg.AlipayGateway = ""
		return nil
	}
	if filled != 4 {
		return errors.New("支付宝配置不完整，需要同时设置 ALIPAY_APP_ID、ALIPAY_PRIVATE_KEY、ALIPAY_PUBLIC_KEY 和 APP_PUBLIC_URL")
	}
	publicURL, err := url.Parse(cfg.PublicBaseURL)
	if err != nil || (publicURL.Scheme != "http" && publicURL.Scheme != "https") || publicURL.Host == "" || publicURL.User != nil || (publicURL.Path != "" && publicURL.Path != "/") || publicURL.RawQuery != "" || publicURL.Fragment != "" {
		return errors.New("APP_PUBLIC_URL 必须是不带路径的 http 或 https 地址")
	}
	if cfg.AlipayGateway == "" {
		cfg.AlipayGateway = alipay.DefaultGateway
	}
	if _, err := alipay.New(cfg.AlipayAppID, cfg.AlipayPrivateKey, cfg.AlipayPublicKey, cfg.AlipayGateway); err != nil {
		return err
	}
	return nil
}

// SQLitePath 是数据库文件的绝对路径。容器里固定为 /data/app.db。
func SQLitePath() (string, error) {
	path := strings.TrimSpace(os.Getenv("SQLITE_PATH"))
	if path == "" {
		return "", errors.New("缺少 SQLITE_PATH")
	}
	if !filepath.IsAbs(path) || strings.Contains(path, "?") {
		return "", errors.New("SQLITE_PATH 必须是绝对路径")
	}
	return path, nil
}
