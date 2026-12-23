package store

import (
	"context"
	"database/sql"
	"sync"
)

// Changes notices whether anything was saved since the last look.
type Changes struct {
	mu   sync.Mutex
	conn *sql.Conn
}

// Watch keeps a connection of its own, because SQLite counts only what others saved.
// Close it before the database.
func Watch(db *sql.DB) (*Changes, error) {
	conn, err := db.Conn(context.Background())
	return &Changes{conn: conn}, err
}

func (c *Changes) Close() error { return c.conn.Close() }

// Version is another number after every saved change, wherever it came from.
func (c *Changes) Version(ctx context.Context) (n int64, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	err = c.conn.QueryRowContext(ctx, `PRAGMA data_version`).Scan(&n)
	return n, err
}
