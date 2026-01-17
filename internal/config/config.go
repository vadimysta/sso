package config

import (
	"flag"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env     string        `yaml:"env" env-default:"local"`
	Storage StorageConfig `yaml:"storage"`
	GRPC    GRPCConfig    `yaml:"grpc"`
	Auth    AuthConfig    `yaml:"auth"`
}

type StorageConfig struct {
	Host     string `yaml:"host" env:"STORAGE_HOST" env-required:"true"`
	Port     string `yaml:"port" env:"STORAGE_PORT" env-required:"true"`
	User     string `yaml:"user" env:"STORAGE_USER" env-required:"true"`
	Password string `yaml:"password" env:"STORAGE_PASSWORD" env-required:"true"`
	DBName   string `yaml:"db_name" env:"STORAGE_DB_NAME" env-required:"true"`
}

type GRPCConfig struct {
	Port    int           `yaml:"port"`
	Timeout time.Duration `yaml:"timeout"`
}

type AuthConfig struct {
	TokenTTL time.Duration `yaml:"token_ttl" env-required:"true"`
}

func MustLoad() *Config {
	configPath := fetchConfigPath()
	if configPath == "" {
		panic("config path is empty")
	}

	return MustLoadPath(configPath)
}

func MustLoadPath(configPath string) *Config {

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		panic("config file does not exist: " + configPath)
	}

	var cfg Config

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		panic("cannot read config: " + err.Error())
	}

	return &cfg
}

func fetchConfigPath() string {
	var res string

	flag.StringVar(&res, "config", "", "path to config file")
	flag.Parse()

	if res == "" {
		res = os.Getenv("CONFIG_PATH")
	}

	return res
}