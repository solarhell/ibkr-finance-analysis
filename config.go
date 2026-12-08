package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/knadh/koanf/parsers/toml/v2"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

type Config struct {
	Token     string            `koanf:"token"`
	AccountID string            `koanf:"account_id"`
	Queries   map[string]string `koanf:"queries"`
	DataDir   string            `koanf:"data_dir"`
}

func LoadConfig() (*Config, error) {
	configPath, err := findConfigPath()
	if err != nil {
		return nil, err
	}

	k := koanf.New(".")
	if loadErr := k.Load(file.Provider(configPath), toml.Parser()); loadErr != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", loadErr)
	}

	var cfg Config
	if unmarshalErr := k.Unmarshal("", &cfg); unmarshalErr != nil {
		return nil, fmt.Errorf("解析配置失败: %w", unmarshalErr)
	}
	if cfg.DataDir == "" {
		cfg.DataDir = "./data"
	}

	if cfg.Token == "" {
		return nil, fmt.Errorf("配置缺少 token")
	}
	if len(cfg.Queries) == 0 {
		return nil, fmt.Errorf("配置缺少 queries")
	}

	// 确保数据目录存在
	absDir, _ := filepath.Abs(cfg.DataDir)
	cfg.DataDir = absDir
	if mkdirErr := os.MkdirAll(cfg.DataDir, 0o750); mkdirErr != nil {
		return nil, fmt.Errorf("创建数据目录失败: %w", mkdirErr)
	}

	return &cfg, nil
}

func findConfigPath() (string, error) {
	candidates := []string{"config.toml"}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		candidates = append(candidates, filepath.Join(home, ".ibkr", "config.toml"))
	}

	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}

	return "", fmt.Errorf("读取配置文件失败: 未找到 config.toml，请在当前目录或 ~/.ibkr/ 下创建配置文件")
}
