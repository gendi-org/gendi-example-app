package main

type Config struct {
	ListenAddr string `long:"listen" env:"LISTEN_ADDR" default:":8080" di-param:"http.listen_addr"`
	PgsqlDSN   string `long:"dsn" env:"PGSQL_DSN" required:"true" di-param:"pgsql_dsn"`
	LogLevel   int    `long:"log-level" env:"LOG_LEVEL" default:"0" di-param:"stdlib.slog.level"`
}
