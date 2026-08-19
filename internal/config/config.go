package config

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
	"strconv"
	"time"
)

type Config struct {
	PublicAddr              string        `yaml:"public_addr"`
	InternalAddr            string        `yaml:"internal_addr"`
	DatabaseURL             string        `yaml:"database_url"`
	InternalKey             string        `yaml:"internal_key"`
	SigningKeyFile          string        `yaml:"signing_key_file"`
	ExportDir               string        `yaml:"export_dir"`
	CheckpointEventInterval int64         `yaml:"checkpoint_event_interval"`
	CheckpointTimeInterval  time.Duration `yaml:"-"`
	IdempotencyTTL          time.Duration `yaml:"-"`
	RequestTimeout          time.Duration `yaml:"-"`
	MaxBodyBytes            int64         `yaml:"max_body_bytes"`
	LogLevel                string        `yaml:"log_level"`
	CheckpointTimeText      string        `yaml:"checkpoint_time_interval"`
	IdempotencyText         string        `yaml:"idempotency_ttl"`
	RequestTimeoutText      string        `yaml:"request_timeout"`
}

func Load(path string) (Config, error) {
	c := Config{PublicAddr: "127.0.0.1:8080", InternalAddr: "127.0.0.1:8081", ExportDir: "exports", CheckpointEventInterval: 100, CheckpointTimeInterval: time.Minute, IdempotencyTTL: 24 * time.Hour, RequestTimeout: 15 * time.Second, MaxBodyBytes: 1 << 20}
	if b, e := os.ReadFile(path); e == nil {
		if e = yaml.Unmarshal(b, &c); e != nil {
			return c, fmt.Errorf("config yaml: %w", e)
		}
	}
	overrides := map[string]*string{"LEDGER_PUBLIC_ADDR": &c.PublicAddr, "LEDGER_INTERNAL_ADDR": &c.InternalAddr, "LEDGER_DATABASE_URL": &c.DatabaseURL, "LEDGER_INTERNAL_KEY": &c.InternalKey, "LEDGER_SIGNING_KEY_FILE": &c.SigningKeyFile, "LEDGER_EXPORT_DIR": &c.ExportDir}
	for k, p := range overrides {
		if v, ok := os.LookupEnv(k); ok {
			*p = v
		}
	}
	if v := os.Getenv("LEDGER_CHECKPOINT_EVENT_INTERVAL"); v != "" {
		n, e := strconv.ParseInt(v, 10, 64)
		if e != nil {
			return c, e
		}
		c.CheckpointEventInterval = n
	}
	durationOverrides := map[string]*time.Duration{
		"LEDGER_CHECKPOINT_TIME_INTERVAL": &c.CheckpointTimeInterval,
		"LEDGER_IDEMPOTENCY_TTL":          &c.IdempotencyTTL,
		"LEDGER_REQUEST_TIMEOUT":          &c.RequestTimeout,
	}
	var e error
	if c.CheckpointTimeText != "" {
		c.CheckpointTimeInterval, e = time.ParseDuration(c.CheckpointTimeText)
		if e != nil {
			return c, e
		}
	}
	if c.IdempotencyText != "" {
		c.IdempotencyTTL, e = time.ParseDuration(c.IdempotencyText)
		if e != nil {
			return c, e
		}
	}
	if c.RequestTimeoutText != "" {
		c.RequestTimeout, e = time.ParseDuration(c.RequestTimeoutText)
		if e != nil {
			return c, e
		}
	}
	for name, target := range durationOverrides {
		if value := os.Getenv(name); value != "" {
			parsed, parseErr := time.ParseDuration(value)
			if parseErr != nil {
				return c, fmt.Errorf("%s: %w", name, parseErr)
			}
			*target = parsed
		}
	}
	if c.DatabaseURL == "" || c.InternalKey == "" {
		return c, fmt.Errorf("database_url and internal_key are required")
	}
	return c, nil
}
