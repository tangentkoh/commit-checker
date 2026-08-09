package database

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
)

var DB *sql.DB

const currentPersonalityKey = "current_personality"

func InitDB() {
	connStr := os.Getenv("DATABASE_URL")
	if connStr == "" {
		log.Println("⚠️ DATABASE_URL が設定されていないため、DB接続をスキップします（メモリ動作モード）")
		return
	}

	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("DB接続エラー: %v", err)
	}

	if err = DB.Ping(); err != nil {
		log.Printf("⚠️ DB Ping失敗: %v (DBなしで続行します)", err)
		// close the failed DB handle and mark as nil so handlers don't try using it
		_ = DB.Close()
		DB = nil
		return
	}

	log.Println("🐘 Neon PostgreSQL に正常に接続しました！")
	createTables()
}

func createTables() {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		github_username VARCHAR(255) UNIQUE NOT NULL,
		affection_score INT DEFAULT 50,
		personality VARCHAR(50) DEFAULT 'tsundere',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS app_settings (
		setting_key VARCHAR(255) PRIMARY KEY,
		setting_value VARCHAR(255) NOT NULL,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS commits (
		id SERIAL PRIMARY KEY,
		github_username VARCHAR(255) NOT NULL,
		commit_hash VARCHAR(255),
		message TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS ai_logs (
		id SERIAL PRIMARY KEY,
		github_username VARCHAR(255) NOT NULL,
		emotional_status VARCHAR(50),
		personality VARCHAR(50),
		message TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`
	_, err := DB.Exec(query)
	if err != nil {
		log.Fatalf("テーブル作成エラー: %v", err)
	}

	_, _ = DB.Exec(
		`INSERT INTO app_settings (setting_key, setting_value) VALUES ($1, $2)
		 ON CONFLICT (setting_key) DO NOTHING`,
		currentPersonalityKey,
		getDefaultPersonality(),
	)

	// 🛡️ リポジトリ機能用のカラムが存在しない場合に追加（安全なマイグレーション）
	_, _ = DB.Exec("ALTER TABLE ai_logs ADD COLUMN IF NOT EXISTS repo_name VARCHAR(255) DEFAULT 'my-awesome-app';")
}

func SetCurrentPersonality(personality string) error {
	if DB == nil {
		return nil
	}

	_, err := DB.Exec(
		`INSERT INTO app_settings (setting_key, setting_value, updated_at)
		 VALUES ($1, $2, NOW())
		 ON CONFLICT (setting_key) DO UPDATE SET setting_value = EXCLUDED.setting_value, updated_at = NOW()`,
		currentPersonalityKey,
		personality,
	)
	return err
}

func GetCurrentPersonality() string {
	if DB != nil {
		var personality string
		err := DB.QueryRow(
			`SELECT setting_value FROM app_settings WHERE setting_key = $1`,
			currentPersonalityKey,
		).Scan(&personality)
		if err == nil && personality != "" {
			return personality
		}
	}

	return getDefaultPersonality()
}

func getDefaultPersonality() string {
	if personality := os.Getenv("PERSONALITY"); personality != "" {
		return personality
	}
	return "tsundere"
}