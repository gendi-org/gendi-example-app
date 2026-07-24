package main

import (
	"github.com/gendi-org/gendi-example-app/internal/slogx"
)

type Config struct {
	ListenAddr string         `long:"listen" env:"LISTEN_ADDR" default:":8080" di-param:"http.listen_addr"`
	PgsqlDSN   string         `long:"dsn" env:"PGSQL_DSN" required:"true" di-param:"pgsql_dsn"`
	LogLevel   slogx.LogLevel `long:"log-level" env:"LOG_LEVEL" default:"INFO" di-param:"stdlib.slog.level"`
}
