package config

import (
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	App      AppConfig
	Server   ServerConfig
	Neo4j    Neo4jConfig
	Postgres PostgresConfig
	JWT      JWTConfig
	Email    EmailConfig
	Auth     AuthConfig
	OTLP     OTLPConfig
	Log      LogConfig
}

type AppConfig struct {
	Env     string // dev, staging, production
	BaseURL string // base URL used in verification email links
}

type ServerConfig struct {
	Host string
	Port int
}

type Neo4jConfig struct {
	URI      string
	User     string
	Password string
}

type PostgresConfig struct {
	DSN string
}

type JWTConfig struct {
	Secret      string
	ExpiryHours int
}

type EmailConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	From     string
}

type AuthConfig struct {
	Pepper string
}

// OTLPConfig controls the two OTLP receiver endpoints.
// GRPCAddr is the gRPC listener (standard port 4317).
// HTTPAddr is the HTTP listener (standard port 4318).
// SystemID is the Neo4j System node that ingested graph nodes will belong to.
type OTLPConfig struct {
	GRPCAddr string
	HTTPAddr string
	SystemID string // UUID of the target System; auto-created as "OTLP" if blank
}

type LogConfig struct {
	Level  string // debug, info, warn, error
	Format string // json, text
}

// Load reads configuration from file and environment variables.
// Environment variables override file values. Prefix: ECOX_
// Example: ECOX_SERVER_PORT=9090
func Load() (*Config, error) {
	v := viper.New()

	setDefaults(v)

	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")

	v.SetEnvPrefix("ECOX")
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("app.env", "dev")

	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("server.port", 8080)

	v.SetDefault("neo4j.uri", "bolt://localhost:7687")
	v.SetDefault("neo4j.user", "neo4j")
	v.SetDefault("neo4j.password", "neo4j")

	v.SetDefault("postgres.dsn", "postgres://postgres:postgres@localhost:5432/ecox?sslmode=disable")

	v.SetDefault("jwt.secret", "change-me-in-production")
	v.SetDefault("jwt.expiryhours", 24)

	v.SetDefault("email.host", "localhost")
	v.SetDefault("email.port", 1025)
	v.SetDefault("email.user", "")
	v.SetDefault("email.password", "")
	v.SetDefault("email.from", "noreply@ecox.local")

	v.SetDefault("app.baseurl", "http://localhost:8080/activate")

	v.SetDefault("auth.pepper", "change-me-in-production")

	v.SetDefault("otlp.grpcaddr", ":4317")
	v.SetDefault("otlp.httpaddr", ":4318")
	v.SetDefault("otlp.systemid", "")

	v.SetDefault("log.level", "info")
	v.SetDefault("log.format", "text")
}
