package db

import (
	"github.com/ClickHouse/clickhouse-go/v2"
)

// NewClickhouse initializes standard *sql.DB, native clickhouse.Conn, and goose.Provider.
func NewClickhouse(dsn string) (clickhouse.Conn, error) {
	opts, err := clickhouse.ParseDSN(dsn)
	if err != nil {
		return nil, err
	}

	conn, err := clickhouse.Open(opts)
	if err != nil {
		return nil, err
	}

	return conn, nil
}
