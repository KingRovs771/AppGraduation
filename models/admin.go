package models

import (
	"database/sql"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type Admin struct {
	ID           int       `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Name         string    `json:"name"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// GetAdminByEmail retrieves an admin by their email address
func GetAdminByEmail(db *sql.DB, email string) (*Admin, error) {
	query := `SELECT id, email, password_hash, name, created_at, updated_at FROM admins WHERE email = ?`
	row := db.QueryRow(query, email)

	var admin Admin
	err := row.Scan(&admin.ID, &admin.Email, &admin.PasswordHash, &admin.Name, &admin.CreatedAt, &admin.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &admin, nil
}

// GetAdminByID retrieves an admin by their ID
func GetAdminByID(db *sql.DB, id int) (*Admin, error) {
	query := `SELECT id, email, password_hash, name, created_at, updated_at FROM admins WHERE id = ?`
	row := db.QueryRow(query, id)

	var admin Admin
	err := row.Scan(&admin.ID, &admin.Email, &admin.PasswordHash, &admin.Name, &admin.CreatedAt, &admin.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &admin, nil
}

// CreateAdmin creates a new admin user
func CreateAdmin(db *sql.DB, email, password, name string) error {
	hashedPassword, err := HashPassword(password)
	if err != nil {
		return err
	}

	query := `INSERT INTO admins (email, password_hash, name) VALUES (?, ?, ?)`
	_, err = db.Exec(query, email, hashedPassword, name)
	return err
}

// UpdateAdminPassword updates the password for an admin
func UpdateAdminPassword(db *sql.DB, adminID int, newPassword string) error {
	hashedPassword, err := HashPassword(newPassword)
	if err != nil {
		return err
	}

	query := `UPDATE admins SET password_hash = ? WHERE id = ?`
	_, err = db.Exec(query, hashedPassword, adminID)
	return err
}

// UpdateAdminProfile updates the profile info for an admin
func UpdateAdminProfile(db *sql.DB, adminID int, email, name string) error {
	query := `UPDATE admins SET email = ?, name = ? WHERE id = ?`
	_, err := db.Exec(query, email, name, adminID)
	return err
}

// HashPassword hashes a plain text password using Bcrypt
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPasswordHash compares a hashed password with a plain text password
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
