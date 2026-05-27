package models

import (
	"database/sql"
	"errors"
	"time"
)

type Student struct {
	ID               int        `json:"id"`
	NISN             string     `json:"nisn"`
	NIS              string     `json:"nis"`
	Name             string     `json:"name"`
	PasswordHash     *string    `json:"-"`
	IsFirstLogin     bool       `json:"is_first_login"`
	Gender           string     `json:"gender"` // "L" atau "P"
	BirthPlace       string     `json:"birth_place"`
	BirthDate        time.Time  `json:"birth_date"`
	CertificateLink  string     `json:"certificate_link"`
	ScoreLiterasi    *float64   `json:"score_literasi"`  // NULL = belum diisi
	ScoreNumerasi    *float64   `json:"score_numerasi"`  // NULL = belum diisi
	IsVerified       bool       `json:"is_verified"`
	VerifiedAt       *time.Time `json:"verified_at"`
	GraduationStatus int        `json:"graduation_status"` // 0: Pending, 1: Lulus, 2: Tidak Lulus
	GraduatedAt      *time.Time `json:"graduated_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// GetStudentByNISN retrieves a student by their NISN
func GetStudentByNISN(db *sql.DB, nisn string) (*Student, error) {
	query := `SELECT id, nisn, nis, name, password_hash, is_first_login, gender, birth_place, birth_date, certificate_link, score_literasi, score_numerasi, is_verified, verified_at, graduation_status, graduated_at, created_at, updated_at FROM students WHERE nisn = ?`
	row := db.QueryRow(query, nisn)

	var s Student
	var passHash sql.NullString
	var certLink sql.NullString
	var scoreLit, scoreNum sql.NullFloat64
	err := row.Scan(&s.ID, &s.NISN, &s.NIS, &s.Name, &passHash, &s.IsFirstLogin, &s.Gender, &s.BirthPlace, &s.BirthDate, &certLink, &scoreLit, &scoreNum, &s.IsVerified, &s.VerifiedAt, &s.GraduationStatus, &s.GraduatedAt, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if passHash.Valid { s.PasswordHash = &passHash.String }
	s.CertificateLink = certLink.String
	if scoreLit.Valid { s.ScoreLiterasi = &scoreLit.Float64 }
	if scoreNum.Valid { s.ScoreNumerasi = &scoreNum.Float64 }
	return &s, nil
}

// GetStudentByID retrieves a student by their ID
func GetStudentByID(db *sql.DB, id int) (*Student, error) {
	query := `SELECT id, nisn, nis, name, password_hash, is_first_login, gender, birth_place, birth_date, certificate_link, score_literasi, score_numerasi, is_verified, verified_at, graduation_status, graduated_at, created_at, updated_at FROM students WHERE id = ?`
	row := db.QueryRow(query, id)

	var s Student
	var passHash sql.NullString
	var certLink sql.NullString
	var scoreLit, scoreNum sql.NullFloat64
	err := row.Scan(&s.ID, &s.NISN, &s.NIS, &s.Name, &passHash, &s.IsFirstLogin, &s.Gender, &s.BirthPlace, &s.BirthDate, &certLink, &scoreLit, &scoreNum, &s.IsVerified, &s.VerifiedAt, &s.GraduationStatus, &s.GraduatedAt, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if passHash.Valid { s.PasswordHash = &passHash.String }
	s.CertificateLink = certLink.String
	if scoreLit.Valid { s.ScoreLiterasi = &scoreLit.Float64 }
	if scoreNum.Valid { s.ScoreNumerasi = &scoreNum.Float64 }
	return &s, nil
}

// FilterParams holds standard sorting/filtering parameters
type FilterParams struct {
	Search      string
	IsVerified  string // "all", "true", "false"
	IsGraduated string // "all" or specific int status ("0", "1", "2")
}

// GetAllStudents retrieves all students with search and filtering
func GetAllStudents(db *sql.DB, fp FilterParams) ([]Student, error) {
	query := `SELECT id, nisn, nis, name, password_hash, is_first_login, gender, birth_place, birth_date, certificate_link, score_literasi, score_numerasi, is_verified, verified_at, graduation_status, graduated_at, created_at, updated_at FROM students WHERE 1=1`
	var args []interface{}

	if fp.Search != "" {
		query += " AND (name LIKE ? OR nisn LIKE ? OR nis LIKE ?)"
		searchVal := "%" + fp.Search + "%"
		args = append(args, searchVal, searchVal, searchVal)
	}

	if fp.IsVerified == "true" {
		query += " AND is_verified = 1"
	} else if fp.IsVerified == "false" {
		query += " AND is_verified = 0"
	}

	if fp.IsGraduated != "" && fp.IsGraduated != "all" {
		query += " AND graduation_status = ?"
		queryParam := 0
		if fp.IsGraduated == "1" {
			queryParam = 1
		} else if fp.IsGraduated == "2" {
			queryParam = 2
		}
		args = append(args, queryParam)
	}

	query += " ORDER BY name ASC"

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var s Student
		var passHash sql.NullString
		var certLink sql.NullString
		var scoreLit, scoreNum sql.NullFloat64
		err := rows.Scan(&s.ID, &s.NISN, &s.NIS, &s.Name, &passHash, &s.IsFirstLogin, &s.Gender, &s.BirthPlace, &s.BirthDate, &certLink, &scoreLit, &scoreNum, &s.IsVerified, &s.VerifiedAt, &s.GraduationStatus, &s.GraduatedAt, &s.CreatedAt, &s.UpdatedAt)
		if err != nil {
			return nil, err
		}
		if passHash.Valid { s.PasswordHash = &passHash.String }
		s.CertificateLink = certLink.String
		if scoreLit.Valid { s.ScoreLiterasi = &scoreLit.Float64 }
		if scoreNum.Valid { s.ScoreNumerasi = &scoreNum.Float64 }
		students = append(students, s)
	}
	return students, nil
}



// CreateOrUpdateStudent inserts a new student or updates their info if the NISN already exists
func CreateOrUpdateStudent(db *sql.DB, s *Student) error {
	query := `
		INSERT INTO students (nisn, nis, name, password_hash, is_first_login, gender, birth_place, birth_date, certificate_link, score_literasi, score_numerasi)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			nis = VALUES(nis),
			name = VALUES(name),
			password_hash = VALUES(password_hash),
			is_first_login = VALUES(is_first_login),
			gender = VALUES(gender),
			birth_place = VALUES(birth_place),
			birth_date = VALUES(birth_date),
			certificate_link = VALUES(certificate_link),
			score_literasi = VALUES(score_literasi),
			score_numerasi = VALUES(score_numerasi)
	`
	_, err := db.Exec(query, s.NISN, s.NIS, s.Name, s.PasswordHash, s.IsFirstLogin, s.Gender, s.BirthPlace, s.BirthDate, s.CertificateLink, s.ScoreLiterasi, s.ScoreNumerasi)
	return err
}

// UpdateStudentPassword updates the password for a student and sets is_first_login to false
func UpdateStudentPassword(db *sql.DB, studentID int, newPassword string) error {
	hashedPassword, err := HashPassword(newPassword)
	if err != nil {
		return err
	}

	query := `UPDATE students SET password_hash = ?, is_first_login = FALSE WHERE id = ?`
	_, err = db.Exec(query, hashedPassword, studentID)
	return err
}

// AdminResetStudentPassword updates the password to the default and sets is_first_login to true
func AdminResetStudentPassword(db *sql.DB, studentID int, defaultPasswordHash string) error {
	query := `UPDATE students SET password_hash = ?, is_first_login = TRUE WHERE id = ?`
	_, err := db.Exec(query, defaultPasswordHash, studentID)
	return err
}

// SetVerificationStatus toggles the verified status of a student
func SetVerificationStatus(db *sql.DB, studentID int, isVerified bool) error {
	var verifiedAt interface{}
	if isVerified {
		now := time.Now()
		verifiedAt = now
	} else {
		verifiedAt = nil
	}

	query := `UPDATE students SET is_verified = ?, verified_at = ? WHERE id = ?`
	_, err := db.Exec(query, isVerified, verifiedAt, studentID)
	return err
}

// SetGraduationStatus updates the graduation status (0: Pending, 1: Lulus, 2: Tidak Lulus) of a student
func SetGraduationStatus(db *sql.DB, studentID int, status int) error {
	var graduatedAt interface{}
	if status == 1 {
		now := time.Now()
		graduatedAt = now
	} else {
		graduatedAt = nil
	}

	query := `UPDATE students SET graduation_status = ?, graduated_at = ? WHERE id = ?`
	_, err := db.Exec(query, status, graduatedAt, studentID)
	return err
}

// SetBulkGraduationStatus changes the graduation status for multiple student IDs
func SetBulkGraduationStatus(db *sql.DB, ids []int, status int) error {
	if len(ids) == 0 {
		return nil
	}

	var graduatedAt interface{}
	if status == 1 {
		graduatedAt = time.Now()
	} else {
		graduatedAt = nil
	}

	// Prepare dynamic SQL for IN clause
	query := `UPDATE students SET graduation_status = ?, graduated_at = ? WHERE id IN (`
	var args []interface{}
	args = append(args, status, graduatedAt)

	for i, id := range ids {
		query += "?"
		if i < len(ids)-1 {
			query += ","
		}
		args = append(args, id)
	}
	query += `)`

	_, err := db.Exec(query, args...)
	return err
}

// Stats holds statistical summaries for the admin dashboard
type Stats struct {
	TotalStudents     int
	VerifiedStudents  int
	GraduatedStudents int
}

// GetStats returns summary statistics of the student table
func GetStats(db *sql.DB) (*Stats, error) {
	var stats Stats
	err := db.QueryRow(`SELECT COUNT(*) FROM students`).Scan(&stats.TotalStudents)
	if err != nil {
		return nil, err
	}

	err = db.QueryRow(`SELECT COUNT(*) FROM students WHERE is_verified = 1`).Scan(&stats.VerifiedStudents)
	if err != nil {
		return nil, err
	}

	err = db.QueryRow(`SELECT COUNT(*) FROM students WHERE graduation_status = 1`).Scan(&stats.GraduatedStudents)
	if err != nil {
		return nil, err
	}

	return &stats, nil
}

// UpdateCertificateLink updates the certificate link for a specific student ID
func UpdateCertificateLink(db *sql.DB, studentID int, link string) error {
	query := `UPDATE students SET certificate_link = ? WHERE id = ?`
	_, err := db.Exec(query, link, studentID)
	return err
}

// UpdateCertificateLinkByNISN updates the certificate link based on NISN (for bulk upload matching)
func UpdateCertificateLinkByNISN(db *sql.DB, nisn string, link string) error {
	query := `UPDATE students SET certificate_link = ? WHERE nisn = ?`
	_, err := db.Exec(query, link, nisn)
	return err
}
