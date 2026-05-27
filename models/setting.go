package models

import (
	"database/sql"
	"errors"
	"time"
)

type Setting struct {
	ID        int       `json:"id"`
	KeyName   string    `json:"key_name"`
	Value     string    `json:"value"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// GetSetting retrieves a configuration value by key_name
func GetSetting(db *sql.DB, key string) (string, error) {
	query := `SELECT value FROM settings WHERE key_name = ?`
	row := db.QueryRow(query, key)

	var value string
	err := row.Scan(&value)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return value, nil
}

// SaveSetting saves or updates a configuration key-value pair
func SaveSetting(db *sql.DB, key, value string) error {
	query := `
		INSERT INTO settings (key_name, value)
		VALUES (?, ?)
		ON DUPLICATE KEY UPDATE value = VALUES(value)
	`
	_, err := db.Exec(query, key, value)
	return err
}

// GetCountdownTime returns the configured graduation announcement datetime
func GetCountdownTime(db *sql.DB) (time.Time, error) {
	val, err := GetSetting(db, "countdown_time")
	if err != nil || val == "" {
		// Return a default date if not configured
		return time.Date(2026, 6, 1, 10, 0, 0, 0, time.Local), nil
	}

	t, err := time.ParseInLocation("2006-01-02 15:04:05", val, time.Local)
	if err != nil {
		// Fallback to simpler date parse
		t, err = time.Parse("2006-01-02", val)
		if err != nil {
			return time.Date(2026, 6, 1, 10, 0, 0, 0, time.Local), nil
		}
	}
	return t, nil
}

// GetTwibbonPath returns the server-side absolute/relative URL of the graduation Twibbon design
func GetTwibbonPath(db *sql.DB) (string, error) {
	val, err := GetSetting(db, "twibbon_image_path")
	if err != nil || val == "" {
		return "/static/img/twibbon_default.png", nil
	}
	return val, nil
}
