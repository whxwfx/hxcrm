package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
	"github.com/subosito/gotenv"
)

const (
	defaultServerPort = 8080
	serverPortFlag    = "port"
	configEnvFile     = "config.env"
)

var bindFlagsOnce sync.Once

func New(path string) (*Config, error) {
	if err := loadConfigEnv(path); err != nil {
		return nil, err
	}
	v, err := newLoader()
	if err != nil {
		return nil, err
	}
	cfg := emptyConfig()
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	if err := Validate(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func emptyConfig() *Config {
	return &Config{
		Server: &ServerConfig{
			Port: defaultServerPort, Mode: "release",
			ReadTimeout: 15 * time.Second, WriteTimeout: 2 * time.Minute,
			IdleTimeout: 2 * time.Minute, StartupTimeout: 2 * time.Minute,
			ShutdownTimeout: 30 * time.Second,
		},
		Database: &DatabaseConfig{
			Driver: "postgres",

			MaxIdleConns: 10,
			MaxOpenConns: 25,
			MaxLifetime:  60 * time.Minute,
		},
		Cache: &CacheConfig{
			Enabled:       "memory",
			Host:          "127.0.0.1",
			Port:          6379,
			CbMaxRequests: 5,
			CbInterval:    time.Minute,
			CbTimeout:     10 * time.Second,
		},
		MQ: &MQConfig{
			URL:            "memory",
			ReconnectDelay: 5 * time.Second,
			MaxRetries:     5,
			PoolSize:       10,
			PublishTimeout: 30 * time.Second,
			ConnectTimeout: 2 * time.Second,
			Prefetch:       16,
		},
		EventBus: &EventBusConfig{
			EventProcessTimeout: 30 * time.Second,
			QueuePrefix:         "event_",
			Durable:             true,
		},
		Logger: &LoggerConfig{
			Level:       "info",
			Encoding:    "json",
			OutputPaths: []string{"logs/app.log"},
			MaxSizeMB:   100,
		},
		Metrics: &MetricsConfig{},
		Docs:    &DocsConfig{},
	}
}

// loadConfigEnv 把目录下的 config.env 读入进程环境。
// 已存在的环境变量优先，不覆盖。文件缺失时沿用默认值和环境变量。
func loadConfigEnv(dir string) error {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return nil
	}
	file := filepath.Join(dir, configEnvFile)
	values, err := gotenv.Read(file)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read %s: %w", file, err)
	}
	for key, val := range values {
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		if err := os.Setenv(key, val); err != nil {
			return fmt.Errorf("set %s: %w", key, err)
		}
	}
	return nil
}

func newLoader() (*viper.Viper, error) {
	v := viper.NewWithOptions(viper.ExperimentalBindStruct())
	v.SetDefault("server.port", defaultServerPort)
	v.SetDefault("server.mode", "release")
	v.SetDefault("server.trusted_proxies", "")
	v.SetDefault("database.driver", "postgres")
	v.SetDefault("server.read_timeout", 15*time.Second)
	v.SetDefault("server.write_timeout", 2*time.Minute)
	v.SetDefault("server.idle_timeout", 2*time.Minute)
	v.SetDefault("server.startup_timeout", 2*time.Minute)
	v.SetDefault("server.shutdown_timeout", 30*time.Second)
	v.SetDefault("database.dsn", "")
	v.SetDefault("database.max_idle_conns", 10)
	v.SetDefault("database.max_open_conns", 25)
	v.SetDefault("database.max_lifetime", 60*time.Minute)
	v.SetDefault("database.debug_sql_enabled", false)
	v.SetDefault("cache.enabled", "memory")
	v.SetDefault("cache.host", "127.0.0.1")
	v.SetDefault("cache.port", 6379)
	v.SetDefault("cache.tls", false)
	v.SetDefault("mq.url", "memory")
	v.SetDefault("mq.connect_timeout", "2s")
	v.SetDefault("eventbus.queue_prefix", "event_")
	v.SetDefault("eventbus.event_process_timeout", "30s")
	v.SetDefault("eventbus.durable", true)
	v.SetDefault("logger.level", "info")
	v.SetDefault("logger.encoding", "json")
	v.SetDefault("logger.output_paths", []string{"logs/app.log"})
	v.SetDefault("logger.max_size_mb", 100)
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AllowEmptyEnv(true)
	if err := bindComponentEnv(v); err != nil {
		return nil, err
	}
	if err := bindCLI(v); err != nil {
		return nil, err
	}
	return v, nil
}

// bindComponentEnv 把组件环境变量绑到配置。
func bindComponentEnv(v *viper.Viper) error {
	binds := [][]string{
		{"channel.base_url", "CHANNEL_BASE_URL"}, {"channel.api_key", "CHANNEL_API_KEY"}, {"channel.account", "CHANNEL_ACCOUNT"}, {"channel.channels", "CHANNEL_CHANNELS"}, {"channel.retention_days", "CHANNEL_RETENTION_DAYS"},
		{"hxgoai.base_url", "HXGOAI_BASE_URL"}, {"hxgoai.api_key", "HXGOAI_API_KEY"}, {"hxgoai.model", "HXGOAI_MODEL"},
		{"hxgoai.timeout", "HXGOAI_TIMEOUT"}, {"hxgoai.micros_per_k", "HXGOAI_MICROS_PER_K"}, {"hxgoai.max_micros", "HXGOAI_MAX_MICROS"},
		{"iam.base_url", "IAM_BASE_URL"},
		{"iam.application", "IAM_APPLICATION"},
		{"iam.audience", "IAM_AUDIENCE"},
		{"iam.token_issuer", "IAM_TOKEN_ISSUER"},
		{"iam.client_id", "IAM_CLIENT_ID"},
		{"iam.client_secret", "IAM_CLIENT_SECRET"},
		{"iam.login_url", "IAM_LOGIN_URL"},
		{"iam.redirect_uri", "IAM_REDIRECT_URI"},
		{"iam.service_id", "IAM_SERVICE_ID"},
		{"iam.service_secret", "IAM_SERVICE_SECRET"},
		{"database.dsn", "DATABASE_DSN"},
		{"metrics.addr", "METRICS_ADDR"},
		{"metrics.token", "METRICS_TOKEN"},
		{"cache.tls", "CACHE_TLS"},
		{"cache.db", "CACHE_DB"},
		{"docs.enabled", "DOCS_ENABLED"},
	}
	for _, names := range binds {
		if err := v.BindEnv(names...); err != nil {
			return fmt.Errorf("bind %s: %w", names[0], err)
		}
	}
	return nil
}

func bindCLI(v *viper.Viper) error {
	bindFlagsOnce.Do(func() {
		if pflag.Lookup(serverPortFlag) == nil {
			pflag.Int(serverPortFlag, defaultServerPort, "The port the server will listen on")
		}
		pflag.CommandLine.ParseErrorsWhitelist.UnknownFlags = true
		if !pflag.Parsed() {
			pflag.Parse()
		}
	})
	if err := v.BindPFlags(pflag.CommandLine); err != nil {
		return fmt.Errorf("failed to bind pflags to viper: %w", err)
	}
	return v.BindPFlag("server.port", pflag.Lookup(serverPortFlag))
}

func validateLogger(c *LoggerConfig) error {
	if c == nil {
		return nil
	}
	switch strings.ToLower(strings.TrimSpace(c.Level)) {
	case "", "debug", "info", "warn", "error", "dpanic", "panic", "fatal":
	default:
		return errors.New("invalid logger.level")
	}
	switch strings.ToLower(strings.TrimSpace(c.Encoding)) {
	case "", "json", "console", "text":
	default:
		return errors.New("invalid logger.encoding")
	}
	if c.MaxSizeMB <= 0 {
		return errors.New("logger.max_size_mb must be positive")
	}
	return nil
}

func postgresDSN(dsn string) bool {
	dsn = strings.TrimSpace(dsn)
	return strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") || strings.Contains(dsn, "host=") || strings.Contains(dsn, "host =")
}

func validateDatabase(db *DatabaseConfig) error {
	if db == nil {
		return errors.New("database config is required")
	}
	switch strings.ToLower(strings.TrimSpace(db.Driver)) {
	case "", "postgres":
	default:
		return errors.New("database.driver must be postgres")
	}
	if strings.TrimSpace(db.DSN) == "" {
		return errors.New("database.dsn is required")
	}
	if !postgresDSN(db.DSN) {
		return errors.New("database.dsn must be a PostgreSQL DSN")
	}
	if db.MaxIdleConns < 0 || db.MaxOpenConns < 1 || db.MaxIdleConns > db.MaxOpenConns || db.MaxLifetime < 0 {
		return errors.New("invalid database pool limits")
	}
	return nil
}

// Validate 校验启动所需最小配置。
func Validate(cfg *Config) error {
	if cfg == nil || cfg.Server == nil {
		return errors.New("server config is required")
	}
	switch cfg.Server.Mode {
	case "debug", "release", "test":
	default:
		return errors.New("invalid server.mode")
	}
	if cfg.Server.ReadTimeout <= 0 || cfg.Server.WriteTimeout <= 0 || cfg.Server.IdleTimeout <= 0 || cfg.Server.StartupTimeout <= 0 || cfg.Server.ShutdownTimeout <= 0 {
		return errors.New("server timeouts must be positive")
	}
	if cfg.Server.Port < 1 || cfg.Server.Port > 65535 {
		return errors.New("server.port must be in 1..65535")
	}
	if err := validateLogger(cfg.Logger); err != nil {
		return err
	}
	if err := validateDatabase(cfg.Database); err != nil {
		return err
	}
	if c := cfg.Channel; c != (ChannelConfig{}) {
		if c.RetentionDays < 0 || c.RetentionDays > 365 {
			return errors.New("channel.retention_days must be in 0..365")
		}
		if c.BaseURL != "" || c.APIKey != "" || c.Account != "" || c.Channels != "" {
			u, err := url.Parse(c.BaseURL)
			if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Path != "" && u.Path != "/" || c.APIKey == "" || strings.ContainsAny(c.APIKey, " \r\t\n") || strings.TrimSpace(c.Account) == "" || len(c.Account) > 80 {
				return errors.New("invalid channel HTTPS origin, account or key")
			}
			for _, name := range strings.Split(c.Channels, ",") {
				switch name {
				case "phone", "sms", "email", "wechat":
				default:
					return errors.New("invalid channel allowlist")
				}
			}
		}
	}
	if x := cfg.HXGoAI; x != (HXGoAIConfig{}) {
		u, err := url.Parse(x.BaseURL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Path != "" && u.Path != "/" {
			return errors.New("hxgoai.base_url must be an HTTPS origin")
		}
		if strings.TrimSpace(x.Model) == "" || strings.TrimSpace(x.APIKey) == "" || strings.ContainsAny(x.APIKey, " \t\r\n") || len(x.Model) > 120 {
			return errors.New("hxgoai model and service API key are required")
		}
		if x.Timeout <= 0 || x.Timeout > 60*time.Second || x.MicrosPerK < 1 || x.MicrosPerK > 1000000000 || x.MaxMicros < 1 {
			return errors.New("hxgoai requires a timeout up to 60s, a token price and a per-request budget")
		}
	}
	if x := cfg.IAM; x != (IAMConfig{}) {
		if !regexp.MustCompile(`^[a-z][a-z0-9_-]{1,30}$`).MatchString(x.Application) || x.Application == "iam" || !regexp.MustCompile(`^[a-z][a-z0-9_.-]{0,99}$`).MatchString(x.Audience) {
			return errors.New("iam.application and iam.audience must identify a registered application and service")
		}
		if x.LoginURL != "" || x.ClientID != "" || x.RedirectURI != "" || x.ClientSecret != "" {
			if x.ClientID == "" || len(x.ClientID) > 64 || x.ClientSecret == "" || len(x.ClientSecret) > 128 || strings.ContainsAny(x.ClientID+x.ClientSecret, " \t\r\n") {
				return errors.New("iam requires confidential web client credentials")
			}
			for raw, path := range map[string]string{x.LoginURL: "", x.RedirectURI: "/api/v1/sso/callback"} {
				u, err := url.Parse(raw)
				if err != nil || u.Hostname() == "" || u.User != nil || u.Scheme != "https" || u.EscapedPath() != path || strings.ContainsAny(raw, "?#") || len(raw) > 500 || x.LoginURL == x.RedirectURI {
					return errors.New("iam.login_url must be an HTTPS origin and iam.redirect_uri an HTTPS /api/v1/sso/callback URL")
				}
			}
		}
		u, err := url.Parse(cfg.IAM.BaseURL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
			return errors.New("iam.base_url must be an HTTPS service address")
		}
		if x.ServiceID == "" || x.ServiceSecret == "" || strings.ContainsAny(x.ServiceID+x.ServiceSecret, " \t\r\n") {
			return errors.New("iam service credentials are required")
		}
	}
	if cfg.Cache == nil {
		return errors.New("cache config is required")
	}
	if cfg.Cache.Enabled != "memory" && cfg.Cache.Enabled != "redis" {
		return errors.New("cache.enabled must be memory or redis")
	}
	if cfg.Cache.Enabled == "redis" && (cfg.Cache.Port < 0 || cfg.Cache.Port > 65535) {
		return errors.New("cache.port must be in 0..65535")
	}
	if cfg.MQ == nil {
		return errors.New("mq config is required")
	}
	if cfg.MQ.ConnectTimeout <= 0 || cfg.MQ.PublishTimeout <= 0 || cfg.MQ.Prefetch <= 0 || cfg.MQ.PoolSize <= 0 || cfg.MQ.MaxRetries < 0 {
		return errors.New("invalid MQ limits")
	}
	if cfg.EventBus == nil {
		return errors.New("eventbus config is required")
	}
	if cfg.EventBus.EventProcessTimeout <= 0 {
		return errors.New("eventbus.event_process_timeout must be positive")
	}
	if cfg.EventBus.Type != "" || cfg.EventBus.MaxEventQueueSize != 0 {
		return errors.New("unsupported eventbus.type or eventbus.max_event_queue_size, configure mq.url")
	}
	if cfg.Server.Mode == "release" {
		return validateRelease(cfg)
	}
	return nil
}
