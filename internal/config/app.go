package config

import (
	"os"
	"time"

	"github.com/joeshaw/envdecode"
	"github.com/joho/godotenv"
	"go.uber.org/fx"
)

type Config struct {
	App       AppConfig
	Database  DatabaseConfig
	S3        AWSConfig
	Redis     RedisConfig
	Security  SecurityConfig
	Mail      MailConfig
	RateLimit RateLimitConfig
	Seed      SeedConfig
}

type AppConfig struct {
	Name string `env:"APP_NAME,default=go-boilerplate"`
	Port string `env:"PORT,default=4000"`
}

type DatabaseConfig struct {
	DatabaseURL string `env:"DATABASE_URL,default=postgres://user:pass@localhost:5432/testdemo"`
}

type AWSConfig struct {
	AWSAccessKeyID     string `env:"AWS_ACCESS_KEY_ID"`
	AWSSecretAccessKey string `env:"AWS_SECRET_ACCESS_KEY"`
	AWSRegion          string `env:"AWS_REGION,default=us-east-1"`
	AWSBucket          string `env:"AWS_BUCKET"`
	AWSURL             string `env:"AWS_URL"`
	AWSEndpoint        string `env:"AWS_ENDPOINT"`
}

type RedisConfig struct {
	RedisURL string `env:"REDIS_URL,default=redis://localhost:6379/0"`
}

type SecurityConfig struct {
	JWTSecret string `env:"JWT_SECRET,default=secret"`
}

type MailConfig struct {
	Hostname    string `env:"MAIL_HOST,default=localhost"`
	User        string `env:"MAIL_USERNAME,default=admin"`
	Password    string `env:"MAIL_PASSWORD,default=admin"`
	FromAddress string `env:"MAIL_FROM_ADDRESS,default=admin@localhost"`
	Port        uint16 `env:"MAIL_PORT,default=25"`
}

type RateLimitConfig struct {
	// RATE_LIMIT_ENABLED turns on the per-IP limiter (backed by Redis) for every route.
	Enabled              bool          `env:"RATE_LIMIT_ENABLED,default=false"`
	RateLimitMaxRequests int64         `env:"RATE_LIMIT_MAX_REQUESTS,default=10"`
	RateLimitDuration    time.Duration `env:"RATE_LIMIT_DURATION,default=1m"`
}

// SeedConfig is read by `app seed`. Leave the email or password empty
// to skip seeding.
type SeedConfig struct {
	SystemAdminEmail    string `env:"SYSTEM_ADMIN_EMAIL"`
	SystemAdminPassword string `env:"SYSTEM_ADMIN_PASSWORD"`
	SystemAdminName     string `env:"SYSTEM_ADMIN_NAME"`
}

func NewConfig() (*Config, error) {
	// Outside Kubernetes, read a local .env if there is one. Variables already
	// set in the environment win over the file.
	if _, exists := os.LookupEnv("KUBERNETES_SERVICE_HOST"); !exists {
		_ = godotenv.Load()
	}

	var cfg Config
	err := envdecode.StrictDecode(&cfg)
	if err != nil {
		panic(err)
	}

	return &cfg, err
}

var Module = fx.Module("config", fx.Provide(NewConfig))
