package db

import (
	"database/sql"
	"testing"
	"time"
)

func Test_postgres_pool_limits(t *testing.T) {
	if postgresConnMaxIdleTime != 5*time.Minute {
		t.Fatalf("postgresConnMaxIdleTime = %v, want 5m", postgresConnMaxIdleTime)
	}
	if postgresConnMaxLifetime != time.Hour {
		t.Fatalf("postgresConnMaxLifetime = %v, want 1h", postgresConnMaxLifetime)
	}
}

func Test_limitConnAge(t *testing.T) {

	// database/sql runs its connection cleaner at most once a second.
	const short = 50 * time.Millisecond
	const deadline = 5 * time.Second

	waitFor := func(t *testing.T, db *sql.DB, closed func(sql.DBStats) int64) {
		t.Helper()
		if err := db.Ping(); err != nil {
			t.Fatalf("Ping failed: %v", err)
		}
		end := time.Now().Add(deadline)
		for time.Now().Before(end) {
			if closed(db.Stats()) > 0 {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatalf("no connection was closed within %v; stats: %+v", deadline, db.Stats())
	}

	open := func(t *testing.T) *sql.DB {
		t.Helper()
		db, err := sql.Open("sqlite3", ":memory:")
		if err != nil {
			t.Fatalf("sql.Open failed: %v", err)
		}
		t.Cleanup(func() { _ = db.Close() })
		return db
	}

	t.Run("idle_connection_is_closed_after_max_idle_time", func(t *testing.T) {
		db := open(t)
		limitConnAge(db, short, time.Hour)
		waitFor(t, db, func(s sql.DBStats) int64 { return s.MaxIdleTimeClosed })
	})

	t.Run("connection_is_closed_after_max_lifetime", func(t *testing.T) {
		db := open(t)
		limitConnAge(db, time.Hour, short)
		waitFor(t, db, func(s sql.DBStats) int64 { return s.MaxLifetimeClosed })
	})
}
