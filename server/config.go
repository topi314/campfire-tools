package server

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/topi314/campfire-tools/internal/xtime"
	"github.com/topi314/campfire-tools/server/auth"
	"github.com/topi314/campfire-tools/server/campfire"
	"github.com/topi314/campfire-tools/server/cauth"
	"github.com/topi314/campfire-tools/server/database"
)

func LoadConfig(cfgPath string) (Config, error) {
	file, err := os.Open(cfgPath)
	if err != nil {
		return Config{}, fmt.Errorf("failed to open config file: %w", err)
	}
	defer func() {
		_ = file.Close()
	}()

	cfg := defaultConfig()
	if _, err = toml.NewDecoder(file).Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("failed to decode config file: %w", err)
	}

	return cfg, nil
}

func defaultConfig() Config {
	return Config{
		Log: LogConfig{
			Level:     slog.LevelInfo,
			Format:    LogFormatText,
			AddSource: false,
		},
		Server: ServerConfig{
			TrackerAddr: ":8084",
		},
		Database: database.Config{
			Host:     "localhost",
			Port:     5432,
			Username: "postgres",
			Password: "password",
			Database: "campfire-tools",
		},
		Campfire: campfire.Config{
			Every:      xtime.Duration(1 * time.Second),
			Burst:      40,
			MaxRetries: 3,
		},
	}
}

type Config struct {
	Dev                        bool `toml:"dev"`
	WarnUnknownEventCategories bool `toml:"warn_unknown_event_categories"`
	// NoBackgroundJobs turns off the importers, for a second server on the same database, like during development.
	NoBackgroundJobs bool                `toml:"no_background_jobs"`
	Log              LogConfig           `toml:"log"`
	Server           ServerConfig        `toml:"server"`
	Database         database.Config     `toml:"database"`
	Campfire         campfire.Config     `toml:"campfire"`
	DiscordAuth      auth.Config         `toml:"discord_auth"`
	CampfireAuth     cauth.Config        `toml:"campfire_auth"`
	Notifications    NotificationsConfig `toml:"notifications"`
	Wrapped          WrappedConfig       `toml:"wrapped"`
	API              APIConfig           `toml:"api"`
	Map              MapConfig           `toml:"map"`
}

func (c Config) String() string {
	return fmt.Sprintf("Dev: %t\nWarnUnknownEventCategories: %t\nLog: %s\nServer: %s\nDatabase: %s\nCampfire: %s\nDiscordAuth: %s\nCampfireAuth: %s\nNotifications: %s\nWrapped: %s\nAPI: %s\nMap: %s",
		c.Dev,
		c.WarnUnknownEventCategories,
		c.Log,
		c.Server,
		c.Database,
		c.Campfire,
		c.DiscordAuth,
		c.CampfireAuth,
		c.Notifications,
		c.Wrapped,
		c.API,
		c.Map,
	)
}

type APIConfig struct {
	// RequireToken rejects /api requests without an API token. Without it, requests without a token still work,
	// so tokens can be handed out before they are required.
	RequireToken bool `toml:"require_token"`
}

func (c APIConfig) String() string {
	return fmt.Sprintf("\n RequireToken: %t", c.RequireToken)
}

type MapConfig struct {
	// CartoAPIKey goes to the browser, which adds it to the URLs of the CARTO map tiles. Without it the tiles are
	// watermarked. Get one at https://carto.com/basemaps/apikey.
	CartoAPIKey string `toml:"carto_api_key"`
	// EsriAPIKey goes to the browser, which loads the satellite tiles of Esri with it. Esri only allows its tiles
	// for free with an account. Make one at https://location.arcgis.com and a key with the basemaps privilege.
	EsriAPIKey string `toml:"esri_api_key"`
}

func (c MapConfig) String() string {
	return fmt.Sprintf("\n CartoAPIKey: %s\n EsriAPIKey: %s", strings.Repeat("*", len(c.CartoAPIKey)), strings.Repeat("*", len(c.EsriAPIKey)))
}

type LogFormat string

const (
	LogFormatJSON LogFormat = "json"
	LogFormatText LogFormat = "text"
)

type LogConfig struct {
	Level     slog.Level `toml:"level"`
	Format    LogFormat  `toml:"format"`
	AddSource bool       `toml:"add_source"`
}

func (c LogConfig) String() string {
	return fmt.Sprintf("\n Level: %s\n Format: %s\n AddSource: %t",
		c.Level,
		c.Format,
		c.AddSource,
	)
}

type ServerConfig struct {
	TrackerAddr      string `toml:"tracker_addr"`
	PublicTrackerURL string `toml:"public_tracker_url"`
	// PublicRewardsURL is where the links and QR codes of rewards point to. It is served by the same server as the
	// tracker; the domain only has to lead there.
	PublicRewardsURL string `toml:"public_rewards_url"`
	// TrustedProxies is how many reverse proxies are in front of the server. The address of a visitor is then the one
	// that many entries from the right of X-Forwarded-For, which each proxy appends to; the entries further left come
	// from the visitor and can be anything. 0 uses the address of the connection.
	TrustedProxies int `toml:"trusted_proxies"`
}

func (c ServerConfig) String() string {
	return fmt.Sprintf("\n TrackerAddr: %s\n PublicTrackerURL: %s\n PublicRewardsURL: %s\n TrustedProxies: %d",
		c.TrackerAddr,
		c.PublicTrackerURL,
		c.PublicRewardsURL,
		c.TrustedProxies,
	)
}

type NotificationsConfig struct {
	Enabled    bool   `toml:"enabled"`
	WebhookURL string `toml:"webhook_url"`
}

func (c NotificationsConfig) String() string {
	return fmt.Sprintf("\n Enabled: %t\n WebhookURL: %s",
		c.Enabled,
		c.WebhookURL,
	)
}

type WrappedConfig struct {
	// MusicDir is a folder of audio files offered next to the built-in tracks for Wrapped videos. Empty adds none.
	MusicDir string `toml:"music_dir"`
}

func (c WrappedConfig) String() string {
	return fmt.Sprintf("\n MusicDir: %s", c.MusicDir)
}
