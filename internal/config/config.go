package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

var ErrInvalidConfig = errors.New("invalid configuration")

type Config struct {
	HTTPAddr                                   string
	ReadTimeout, WriteTimeout, ShutdownTimeout time.Duration
	MaxBody, MaxWindow, Workers                int
	Environment                                string
	LogLevel                                   string
	EnableReplay                               bool
	DataDir                                    string
}

func Default() Config {
	return Config{HTTPAddr: ":8080", ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, ShutdownTimeout: 10 * time.Second, MaxBody: 32 << 20, MaxWindow: 1000000, Workers: 4, Environment: "development", LogLevel: "info", DataDir: "./data"}
}
func Load(get func(string) string) (Config, error) {
	c := Default()
	if v := get("HTTP_ADDR"); v != "" {
		c.HTTPAddr = v
	}
	if v := get("SEISMIC_ENV"); v != "" {
		c.Environment = v
	}
	if v := get("SEISMIC_LOG_LEVEL"); v != "" {
		c.LogLevel = v
	}
	if v := get("SEISMIC_DATA_DIR"); v != "" {
		c.DataDir = v
	}
	for _, x := range []struct {
		k   string
		dst *int
	}{{"SEISMIC_MAX_BODY", &c.MaxBody}, {"SEISMIC_MAX_WINDOW", &c.MaxWindow}, {"SEISMIC_WORKERS", &c.Workers}} {
		if v := get(x.k); v != "" {
			n, e := strconv.Atoi(v)
			if e != nil || n < 1 {
				return c, fmt.Errorf("%s must be positive integer", x.k)
			}
			*x.dst = n
		}
	}
	if v := get("SEISMIC_REPLAY"); v != "" {
		c.EnableReplay = strings.EqualFold(v, "true")
	}
	return c, c.Validate()
}
func (c Config) Validate() error {
	if c.HTTPAddr == "" {
		return errors.New("http address required")
	}
	if c.MaxBody < 1024 {
		return errors.New("max body too small")
	}
	if c.MaxWindow < 1 {
		return errors.New("max window must be positive")
	}
	if c.Workers < 1 || c.Workers > 256 {
		return errors.New("workers out of range")
	}
	if c.DataDir == "" {
		return errors.New("data directory required")
	}
	return nil
}
func FromEnv() (Config, error) { return Load(os.Getenv) }

type Limits struct {
	MaxSamples, MaxStations, MaxSegments int
	MaxReplayDuration                    time.Duration
}

func DefaultLimits() Limits {
	return Limits{MaxSamples: 1000000, MaxStations: 10000, MaxSegments: 100000, MaxReplayDuration: 24 * time.Hour}
}
func (l Limits) Validate() error {
	if l.MaxSamples < 1 || l.MaxStations < 1 || l.MaxSegments < 1 {
		return errors.New("limits must be positive")
	}
	return nil
}
