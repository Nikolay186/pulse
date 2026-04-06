package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	IngestionApiHTTPPort      string `envconfig:"INGESTION_API_HTTP_PORT" default:"3000"`
	GRPCPort                  string `envconfig:"GRPC_PORT" default:"5000"`
	EventGeneratorApiHTTPPort string `envconfig:"EVENT_GENERATOR_API_HTTP_PORT" default:"3001"`
	MetricsPort               string `envconfig:"METRICS_PORT" default:"8081"`
	IngestionApiUrl           string `envconfig:"INGESTION_API_URL" default:"http://localhost:3000"`
	LogLevel                  string `envconfig:"LOG_LEVEL" default:"info"`

	JWTSecret string `envconfig:"JWT_SECRET" required:"true"`

	DBUrl        string `envconfig:"DB_URL" required:"true"`
	RedisAddress string `envconfig:"REDIS_URL" required:"true"`

	KafkaBrokers []string `envconfig:"KAFKA_BROKERS" required:"true"`

	ClickHouseHost     string `envconfig:"CLICKHOUSE_HOST" required:"true"`
	ClickHousePort     string `envconfig:"CLICKHOUSE_PORT" default:"9000"`
	ClickHouseDB       string `envconfig:"CLICKHOUSE_DB" required:"true"`
	ClickHouseUser     string `envconfig:"CLICKHOUSE_USER" default:"default"`
	ClickHousePassword string `envconfig:"CLICKHOUSE_PASSWORD"`

	QueryServiceGRPCUrl string `envconfig:"QUERY_SERVICE_GRPC_URL" required:"true"`

	OTLPEndpoint string `envconfig:"OTLP_ENDPOINT" default:"localhost:4318"`
	ServiceName  string `envconfig:"SERVICE_NAME" default:"unknown"`

	HTTPReadTimeout        time.Duration `envconfig:"HTTP_READ_TIMEOUT" default:"5s"`
	HTTPWriteTimeout       time.Duration `envconfig:"HTTP_WRITE_TIMEOUT" default:"10s"`
	HTTPIdleTimeout        time.Duration `envconfig:"HTTP_IDLE_TIMEOUT" default:"60s"`
	GRPCTimeout            time.Duration `envconfig:"GRPC_TIMEOUT" default:"5s"`
	ClickHouseFlushTimeout time.Duration `envconfig:"CH_FLUSH_TIMEOUT" default:"5s"`
}

func Load() (Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	return cfg, nil
}
