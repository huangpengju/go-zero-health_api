package checker

import (
	"context"
	"database/sql"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type DBChecker struct {
	dataSource string
}

func NewDBChecker(dataSource string) *DBChecker {
	return &DBChecker{dataSource: dataSource}
}

func (c *DBChecker) Enabled() bool {
	return c != nil && c.dataSource != ""
}

func (c *DBChecker) Ping(ctx context.Context) error {
	if !c.Enabled() {
		return nil
	}

	db, err := sql.Open("mysql", c.dataSource)
	if err != nil {
		return err
	}
	defer db.Close()

	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	return db.PingContext(pingCtx)
}
