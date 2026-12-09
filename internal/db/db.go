package db

import (
	"database/sql"
	_ "embed"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed seed.sql
var seedSQL string

const schemaSQL = `
CREATE TABLE IF NOT EXISTS dish (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	category TEXT NOT NULL,
	spicy_level INTEGER DEFAULT 0,
	cook_time INTEGER DEFAULT 30,
	kid_friendly INTEGER DEFAULT 0,
	elder_friendly INTEGER DEFAULT 1,
	description TEXT,
	tags TEXT,
	is_active INTEGER DEFAULT 1,
	sort_order INTEGER DEFAULT 0,
	created_at TEXT DEFAULT (datetime('now', 'localtime')),
	updated_at TEXT DEFAULT (datetime('now', 'localtime')),
	deleted INTEGER DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_dish_category ON dish(category);
CREATE INDEX IF NOT EXISTS idx_dish_active ON dish(is_active);

CREATE TABLE IF NOT EXISTS dish_ingredient (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	dish_id INTEGER NOT NULL,
	name TEXT NOT NULL,
	amount REAL,
	unit TEXT,
	category TEXT,
	is_optional INTEGER DEFAULT 0,
	sort_order INTEGER DEFAULT 0,
	FOREIGN KEY (dish_id) REFERENCES dish(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_ingredient_dish ON dish_ingredient(dish_id);

CREATE TABLE IF NOT EXISTS meal_record (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	meal_date TEXT NOT NULL,
	meal_type TEXT DEFAULT 'dinner',
	notes TEXT,
	created_at TEXT DEFAULT (datetime('now', 'localtime')),
	updated_at TEXT DEFAULT (datetime('now', 'localtime')),
	deleted INTEGER DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_meal_record_date ON meal_record(meal_date);

CREATE TABLE IF NOT EXISTS meal_record_dish (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	meal_record_id INTEGER NOT NULL,
	dish_id INTEGER NOT NULL,
	role TEXT NOT NULL,
	rating INTEGER,
	FOREIGN KEY (meal_record_id) REFERENCES meal_record(id) ON DELETE CASCADE,
	FOREIGN KEY (dish_id) REFERENCES dish(id)
);
CREATE INDEX IF NOT EXISTS idx_mrd_record ON meal_record_dish(meal_record_id);
CREATE INDEX IF NOT EXISTS idx_mrd_dish ON meal_record_dish(dish_id);

CREATE TABLE IF NOT EXISTS family_member (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	relation TEXT,
	spicy_max INTEGER DEFAULT 3,
	notes TEXT,
	allergies TEXT,
	is_active INTEGER DEFAULT 1,
	created_at TEXT DEFAULT (datetime('now', 'localtime')),
	updated_at TEXT DEFAULT (datetime('now', 'localtime')),
	deleted INTEGER DEFAULT 0
);
`

// Open 打开或初始化 SQLite 数据库
func Open(dbPath string) (*sql.DB, error) {
	if dir := filepath.Dir(dbPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create db dir: %w", err)
		}
	}

	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)&_pragma=busy_timeout(5000)", dbPath)
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// SQLite 单连接写入最稳，同时极度省内存
	conn.SetMaxOpenConns(1)

	if err := conn.Ping(); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	if _, err := conn.Exec(schemaSQL); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}

	if err := seedIfEmpty(conn); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("seed data: %w", err)
	}

	return conn, nil
}

func seedIfEmpty(conn *sql.DB) error {
	var count int
	if err := conn.QueryRow("SELECT COUNT(*) FROM dish").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	lines := strings.Split(seedSQL, "\n")
	inserted := 0
	for _, line := range lines {
		stmt := strings.TrimSpace(line)
		if stmt == "" || strings.HasPrefix(stmt, "--") {
			continue
		}
		if _, err := tx.Exec(stmt); err != nil {
			return fmt.Errorf("exec seed line %d (%s): %w", inserted+1, stmt, err)
		}
		inserted++
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	log.Printf("SQLite 首次初始化完成，已导入 %d 条内置川菜/食材/家庭成员数据", inserted)
	return nil
}
