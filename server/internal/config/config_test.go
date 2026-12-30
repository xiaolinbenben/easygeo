package config

import "testing"

func TestLoad(t *testing.T) {
	t.Setenv("SQLITE_PATH", "/data/app.db")
	t.Setenv("ENCRYPTION_KEY", "test-key")
	t.Setenv("ALIPAY_APP_ID", "")
	t.Setenv("ALIPAY_PRIVATE_KEY", "")
	t.Setenv("ALIPAY_PUBLIC_KEY", "")
	t.Setenv("ALIPAY_GATEWAY", "")
	t.Setenv("APP_PUBLIC_URL", "")

	cfg, err := Load(":8000")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":8000" {
		t.Fatalf("Addr = %q, want :8000", cfg.Addr)
	}
	if cfg.EncryptionKey != "test-key" {
		t.Fatalf("EncryptionKey = %q, want test-key", cfg.EncryptionKey)
	}
	if cfg.SQLitePath != "/data/app.db" {
		t.Fatalf("SQLitePath = %q", cfg.SQLitePath)
	}
	if cfg.AlipayAppID != "" || cfg.AlipayGateway != "" || cfg.PublicBaseURL != "" {
		t.Fatalf("empty alipay config was kept: %+v", cfg)
	}
}

func TestLoadRejectsPartialOrInvalidAlipayConfig(t *testing.T) {
	t.Setenv("SQLITE_PATH", "/data/app.db")
	t.Setenv("ENCRYPTION_KEY", "test-key")
	t.Setenv("ALIPAY_APP_ID", "2021000000000000")
	t.Setenv("ALIPAY_PRIVATE_KEY", "")
	t.Setenv("ALIPAY_PUBLIC_KEY", "")
	t.Setenv("ALIPAY_GATEWAY", "")
	t.Setenv("APP_PUBLIC_URL", "")
	if _, err := Load(":8000"); err == nil {
		t.Fatal("partial alipay config was accepted")
	}

	t.Setenv("ALIPAY_PRIVATE_KEY", "not-a-key")
	t.Setenv("ALIPAY_PUBLIC_KEY", "not-a-key")
	t.Setenv("APP_PUBLIC_URL", "ftp://geo.example.com/app")
	if _, err := Load(":8000"); err == nil {
		t.Fatal("invalid public url was accepted")
	}

	t.Setenv("APP_PUBLIC_URL", "https://geo.example.com")
	t.Setenv("ALIPAY_GATEWAY", "http://openapi.alipay.com/gateway.do")
	if _, err := Load(":8000"); err == nil {
		t.Fatal("http alipay gateway was accepted")
	}
}

func TestSQLitePathRejectsMissingOrRelative(t *testing.T) {
	t.Setenv("SQLITE_PATH", "")
	if _, err := SQLitePath(); err == nil {
		t.Fatal("missing path returned a database path")
	}
	t.Setenv("SQLITE_PATH", "data/app.db")
	if _, err := SQLitePath(); err == nil {
		t.Fatal("relative path returned a database path")
	}
}
