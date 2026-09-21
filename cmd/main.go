package main

import (
	"log/slog"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/gofiber/fiber/v3"
)

func main() {
	app := fiber.New()

	chConn := clickhouse.Open(&clickhouse.Options{
		Protocol:             0,
		ClientInfo:           clickhouse.ClientInfo{},
		TLS:                  nil,
		Addr:                 nil,
		Auth:                 clickhouse.Auth{},
		DialContext:          nil,
		DialStrategy:         nil,
		Debug:                false,
		Debugf:               nil,
		Logger:               nil,
		Settings:             nil,
		Compression:          nil,
		DialTimeout:          0,
		MaxOpenConns:         0,
		MaxIdleConns:         0,
		ConnMaxLifetime:      0,
		ConnOpenStrategy:     0,
		FreeBufOnConnRelease: false,
		HttpHeaders:          nil,
		HttpUrlPath:          "",
		HttpMaxConnsPerHost:  0,
		BlockBufferSize:      0,
		MaxCompressionBuffer: 0,
		HTTPProxyURL:         nil,
		GetJWT:               nil,
		ReadTimeout:          0,
		TransportFunc:        nil,
	})

	if err := app.Listen(":3000"); err != nil {
		slog.Error("Failed to start server", err)
		panic(err)
	}
}
