package handlers

import (
	"database/sql"
	"encoding/csv"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"fmt"
	"strconv"
	"strings"
	"time"

	"announce_tka_gra/models"

	"github.com/dchest/captcha"
)

// Helper to check admin session
func GetLoggedAdminUser(r *http.Request, db *sql.DB) (*models.Admin, string, error) {
	cookie, err := r.Cookie("admin_session")
	if err != nil {
		return nil, "", nil
	}

	SessionMutex.RLock()
	adminID, exists := AdminSessions[cookie.Value]
	SessionMutex.RUnlock()

	if !exists {
		return nil, "", nil
	}

	admin, err := models.GetAdminByID(db, adminID)
	if err != nil {
		return nil, "", err
	}

	return admin, cookie.Value, nil
}

// AdminDashboardView renders the parent admin dashboard
func AdminDashboardView(w http.ResponseWriter, r *http.Request, db *sql.DB, templates *models.Templates) {
	admin, _, err := GetLoggedAdminUser(r, db)
	if err != nil || admin == nil {
		http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
		return
	}

	// Fetch statistics
	stats, err := models.GetStats(db)
	if err != nil {
		stats = &models.Stats{}
	}

	// Fetch settings for settings tab
	countdownVal, err := models.GetSetting(db, "countdown_time")
	if err != nil || countdownVal == "" {
		countdownVal = "2026-06-01T10:00"
	} else {
		// Reformat YYYY-MM-DD HH:MM:SS to YYYY-MM-DDTHH:MM for HTML5 datetime-local
		t, err := time.Parse("2006-01-02 15:04:05", countdownVal)
		if err == nil {
			countdownVal = t.Format("2006-01-02T15:04")
		}
	}

	twibbonPath, err := models.GetTwibbonPath(db)
	if err != nil {
		twibbonPath = "/static/img/twibbon_default.png"
	}

	data := map[string]interface{}{
		"Admin":         admin,
		"IsAdminLogged": true,
		"Stats":         stats,
		"CountdownVal":  countdownVal,
		"TwibbonPath":   twibbonPath,
	}

	templates.Render(w, "admin/dashboard.html", data)
}

// AdminLoginAction processes post request for admin login (verifying email, password, and captcha)
func AdminLoginAction(w http.ResponseWriter, r *http.Request, db *sql.DB, templates *models.Templates) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Gagal mengolah data form", http.StatusBadRequest)
		return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")
	captchaID := r.FormValue("captcha_id")
	captchaVal := r.FormValue("captcha_val")

	// Validate Captcha
	if !githubCaptchaVerify(captchaID, captchaVal) {
		data := map[string]interface{}{
			"Error":          "Visual Captcha tidak valid! Harap masukkan kode dengan benar.",
			"CaptchaID":      models.GetFreshCaptchaID(), // helper to get new
			"Email":          email,
			"IsAdminLogged":  false,
			"IsStudentLogged": false,
		}
		templates.Render(w, "login_admin.html", data)
		return
	}

	admin, err := models.GetAdminByEmail(db, email)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if admin == nil || !models.CheckPasswordHash(password, admin.PasswordHash) {
		// Invalid email/password
		data := map[string]interface{}{
			"Error":          "Email atau Kata Sandi salah! Silakan coba lagi.",
			"CaptchaID":      models.GetFreshCaptchaID(),
			"Email":          email,
			"IsAdminLogged":  false,
			"IsStudentLogged": false,
		}
		templates.Render(w, "login_admin.html", data)
		return
	}

	// Login success -> generate token and save session
	token := GenerateSecureToken()
	SessionMutex.Lock()
	AdminSessions[token] = admin.ID
	adminSessionExpiry[token] = time.Now().Add(adminSessionTTL)
	SessionMutex.Unlock()

	// Write session cookie
	cookie := &http.Cookie{
		Name:     "admin_session",
		Value:    token,
		Path:     "/",
		Expires:  time.Now().Add(adminSessionTTL),
		HttpOnly: true,
		Secure:   false,
	}
	http.SetCookie(w, cookie)

	http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
}

// AdminLogoutAction logs out admin
func AdminLogoutAction(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("admin_session")
	if err == nil {
		SessionMutex.Lock()
		delete(AdminSessions, cookie.Value)
		SessionMutex.Unlock()
	}

	ClearSessionCookie(w, "admin_session")
	http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
}

// AdminProfileUpdate processes profile edit (email and name)
func AdminProfileUpdate(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	admin, _, err := GetLoggedAdminUser(r, db)
	if err != nil || admin == nil {
		http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
		return
	}

	_ = r.ParseForm()
	name := r.FormValue("name")
	email := r.FormValue("email")

	err = models.UpdateAdminProfile(db, admin.ID, email, name)
	if err != nil {
		log.Println("Error updating admin profile:", err)
		http.Redirect(w, r, "/admin/dashboard?error=profile", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/admin/dashboard?success=profile", http.StatusSeeOther)
}

// AdminPasswordUpdate processes password change
func AdminPasswordUpdate(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	admin, _, err := GetLoggedAdminUser(r, db)
	if err != nil || admin == nil {
		http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
		return
	}

	_ = r.ParseForm()
	oldPassword := r.FormValue("old_password")
	newPassword := r.FormValue("new_password")

	// Validate credentials
	if !models.CheckPasswordHash(oldPassword, admin.PasswordHash) {
		http.Redirect(w, r, "/admin/dashboard?error=oldpass", http.StatusSeeOther)
		return
	}

	err = models.UpdateAdminPassword(db, admin.ID, newPassword)
	if err != nil {
		log.Println("Error changing password:", err)
		http.Redirect(w, r, "/admin/dashboard?error=passchange", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/admin/dashboard?success=password", http.StatusSeeOther)
}

// AdminStudentsList renders swappable student tables for HTMX lists (verify list vs graduation hub)
func AdminStudentsList(w http.ResponseWriter, r *http.Request, db *sql.DB, templates *models.Templates) {
	admin, _, err := GetLoggedAdminUser(r, db)
	if err != nil || admin == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	listType := r.URL.Query().Get("type")
	search := r.URL.Query().Get("search")
	isGraduatedVal := r.URL.Query().Get("is_graduated")

	fp := models.FilterParams{
		Search:      search,
		IsVerified:  "all",
		IsGraduated: "all",
	}

	if listType == "grad" && isGraduatedVal != "" {
		fp.IsGraduated = isGraduatedVal
	}

	students, err := models.GetAllStudents(db, fp)
	if err != nil {
		log.Println("Error getting student list:", err)
		students = []models.Student{} // return empty list
	}

	data := map[string]interface{}{
		"Students": students,
	}

	w.Header().Set("Content-Type", "text/html")
	if listType == "verify" {
		templates.RenderPartial(w, "components/verify_table.html", data)
	} else {
		templates.RenderPartial(w, "components/grad_table.html", data)
	}
}

// AdminVerifyReset processes single student verification reset via HTMX
func AdminVerifyReset(w http.ResponseWriter, r *http.Request, db *sql.DB, templates *models.Templates) {
	admin, _, err := GetLoggedAdminUser(r, db)
	if err != nil || admin == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	_ = r.ParseForm()
	studentIDStr := r.FormValue("student_id")
	studentID, err := strconv.Atoi(studentIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Reset status in DB
	err = models.SetVerificationStatus(db, studentID, false)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Push success toast notification
	w.Header().Set("HX-Trigger", `{"showToast": {"message": "Status verifikasi berhasil di-reset!", "type": "success"}}`)

	// Return updated table component
	students, _ := models.GetAllStudents(db, models.FilterParams{IsVerified: "all", IsGraduated: "all"})
	templates.RenderPartial(w, "components/verify_table.html", map[string]interface{}{
		"Students": students,
	})
}

// AdminResetStudentPassword processes student password reset via HTMX
func AdminResetStudentPassword(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	admin, _, err := GetLoggedAdminUser(r, db)
	if err != nil || admin == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	_ = r.ParseForm()
	studentIDStr := r.FormValue("student_id")
	studentID, err := strconv.Atoi(studentIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	// Reset password to default: sukowati162*
	defaultPassHash, _ := models.HashPassword("sukowati162*")
	err = models.AdminResetStudentPassword(db, studentID, defaultPassHash)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Push success toast notification
	w.Header().Set("HX-Trigger", `{"showToast": {"message": "Password siswa berhasil di-reset ke default!", "type": "success"}}`)
	w.WriteHeader(http.StatusOK)
}

// AdminGraduateToggle processes single student graduation change via HTMX
func AdminGraduateToggle(w http.ResponseWriter, r *http.Request, db *sql.DB, templates *models.Templates) {
	admin, _, err := GetLoggedAdminUser(r, db)
	if err != nil || admin == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	_ = r.ParseForm()
	studentID, _ := strconv.Atoi(r.FormValue("student_id"))
	status, _ := strconv.Atoi(r.FormValue("status"))

	// Save changes in MySQL
	err = models.SetGraduationStatus(db, studentID, status)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Alert Toast
	msg := "Status kelulusan siswa berhasil di-reset!"
	if status == 1 {
		msg = "Siswa berhasil diluluskan!"
	} else if status == 2 {
		msg = "Siswa dinyatakan tidak lulus!"
	}
	w.Header().Set("HX-Trigger", `{"showToast": {"message": "`+msg+`", "type": "success"}}`)

	// Return updated graduation table component
	students, _ := models.GetAllStudents(db, models.FilterParams{IsVerified: "all", IsGraduated: "all"})
	templates.RenderPartial(w, "components/grad_table.html", map[string]interface{}{
		"Students": students,
	})
}

// AdminGraduateBulk processes array of student ids for bulk graduation via HTMX
func AdminGraduateBulk(w http.ResponseWriter, r *http.Request, db *sql.DB, templates *models.Templates) {
	admin, _, err := GetLoggedAdminUser(r, db)
	if err != nil || admin == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	_ = r.ParseForm()
	status, _ := strconv.Atoi(r.URL.Query().Get("status"))
	studentIdsRaw := r.Form["student_ids"]

	var ids []int
	for _, rawID := range studentIdsRaw {
		id, err := strconv.Atoi(rawID)
		if err == nil {
			ids = append(ids, id)
		}
	}

	if len(ids) > 0 {
		err = models.SetBulkGraduationStatus(db, ids, status)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
	}

	msg := "Berhasil me-reset status kelulusan massal siswa!"
	if status == 1 {
		msg = "Berhasil meluluskan massal siswa!"
	} else if status == 2 {
		msg = "Berhasil menyatakan tidak lulus massal siswa!"
	}
	w.Header().Set("HX-Trigger", `{"showToast": {"message": "`+msg+`", "type": "success"}}`)

	// Return updated graduation table component
	students, _ := models.GetAllStudents(db, models.FilterParams{IsVerified: "all", IsGraduated: "all"})
	templates.RenderPartial(w, "components/grad_table.html", map[string]interface{}{
		"Students": students,
	})
}

// AdminSettingsCountdown updates countdown announcement release schedule
func AdminSettingsCountdown(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	admin, _, err := GetLoggedAdminUser(r, db)
	if err != nil || admin == nil {
		http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
		return
	}

	_ = r.ParseForm()
	countdownRaw := r.FormValue("countdown") // input datetime-local returns YYYY-MM-DDTHH:MM

	// Convert HTML5 datetime string (2026-06-01T10:00) to SQL standard (2026-06-01 10:00:00)
	t, err := time.Parse("2006-01-02T15:04", countdownRaw)
	if err != nil {
		http.Redirect(w, r, "/admin/dashboard?error=dateparse", http.StatusSeeOther)
		return
	}

	sqlFormat := t.Format("2006-01-02 15:04:05")
	err = models.SaveSetting(db, "countdown_time", sqlFormat)
	if err != nil {
		http.Redirect(w, r, "/admin/dashboard?error=dbconfig", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/admin/dashboard?success=countdown", http.StatusSeeOther)
}

// AdminSettingsTwibbon uploads Twibbon PNG Design template
func AdminSettingsTwibbon(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	admin, _, err := GetLoggedAdminUser(r, db)
	if err != nil || admin == nil {
		http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
		return
	}

	// Limit to 4MB file sizes
	_ = r.ParseMultipartForm(4 << 20)
	file, header, err := r.FormFile("twibbon_file")
	if err != nil {
		http.Redirect(w, r, "/admin/dashboard?error=twibbonupload", http.StatusSeeOther)
		return
	}
	defer file.Close()

	// Ensure file is indeed PNG
	if !strings.HasSuffix(strings.ToLower(header.Filename), ".png") {
		http.Redirect(w, r, "/admin/dashboard?error=twibbonformat", http.StatusSeeOther)
		return
	}

	// Target upload directory
	uploadDir := "./static/uploads"
	_ = os.MkdirAll(uploadDir, 0755)

	outPath := filepath.Join(uploadDir, "twibbon_template.png")
	outFile, err := os.Create(outPath)
	if err != nil {
		http.Redirect(w, r, "/admin/dashboard?error=twibboncreate", http.StatusSeeOther)
		return
	}
	defer outFile.Close()

	_, err = io.Copy(outFile, file)
	if err != nil {
		http.Redirect(w, r, "/admin/dashboard?error=twibboncopy", http.StatusSeeOther)
		return
	}

	// Save web asset route to database configurations
	webRoute := "/static/uploads/twibbon_template.png"
	_ = models.SaveSetting(db, "twibbon_image_path", webRoute)

	http.Redirect(w, r, "/admin/dashboard?success=twibbon", http.StatusSeeOther)
}

// AdminStudentsUpload processes student CSV file data parser
func AdminStudentsUpload(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	admin, _, err := GetLoggedAdminUser(r, db)
	if err != nil || admin == nil {
		http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
		return
	}

	_ = r.ParseMultipartForm(2 << 20) // limit 2MB
	file, header, err := r.FormFile("student_file")
	if err != nil {
		http.Redirect(w, r, "/admin/dashboard?error=csvupload", http.StatusSeeOther)
		return
	}
	defer file.Close()

	// BUG-09 Fix: Validate file extension is .csv
	if !strings.HasSuffix(strings.ToLower(header.Filename), ".csv") {
		http.Redirect(w, r, "/admin/dashboard?error=csvformat", http.StatusSeeOther)
		return
	}

	csvReader := csv.NewReader(file)
	// Skip header row
	_, err = csvReader.Read()
	if err != nil {
		http.Redirect(w, r, "/admin/dashboard?error=csvempty", http.StatusSeeOther)
		return
	}

	records, err := csvReader.ReadAll()
	if err != nil {
		http.Redirect(w, r, "/admin/dashboard?error=csvparse", http.StatusSeeOther)
		return
	}

	defaultPassHash, _ := models.HashPassword("sukowati162*")
	successCount := 0
	for _, row := range records {
		if len(row) < 7 {
			continue // skip malformed columns (minimum: nisn,nis,name,gender,birth_place,birth_date,certificate_link)
		}

		nisn := strings.TrimSpace(row[0])
		name := strings.TrimSpace(row[1])
		gender := strings.ToUpper(strings.TrimSpace(row[2]))
		birthPlace := strings.TrimSpace(row[3])
		birthDateStr := strings.TrimSpace(row[4])
		
		nis := ""
		if len(row) > 5 {
			nis = strings.TrimSpace(row[5])
		}

		certificateLink := ""
		if len(row) > 6 {
			certificateLink = strings.TrimSpace(row[6])
		}

		if nisn == "" || name == "" {
			continue // skip empty key values
		}

		// Validate gender value
		if gender != "L" && gender != "P" {
			gender = "L" // default fallback
		}

		if certificateLink == "" {
			// Auto construct path based on NISN
			certificateLink = "/static/uploads/certificates/" + nisn + ".pdf"
		}

		// Parse BirthDate safely
		var birthDate time.Time
		var err error
		
		// Try parsing DD-MM-YYYY first (format dari Excel)
		birthDate, err = time.Parse("02-01-2006", birthDateStr)
		if err != nil {
			// Try DD/MM/YYYY
			birthDate, err = time.Parse("02/01/2006", birthDateStr)
			if err != nil {
				// Try YYYY-MM-DD
				birthDate, err = time.Parse("2006-01-02", birthDateStr)
				if err != nil {
					// fallback parse
					birthDate = time.Date(2008, 1, 1, 0, 0, 0, 0, time.Local)
				}
			}
		}

		// Parse optional score columns (boleh kosong/tidak ada)
		var scoreLiterasi, scoreNumerasi *float64
		if len(row) > 7 && strings.TrimSpace(row[7]) != "" {
			if v, err := fmt.Sscanf(strings.TrimSpace(row[7]), "%f", new(float64)); v == 1 && err == nil {
				tmp, _ := strconv.ParseFloat(strings.TrimSpace(row[7]), 64)
				scoreLiterasi = &tmp
			}
		}
		if len(row) > 8 && strings.TrimSpace(row[8]) != "" {
			if v, err := fmt.Sscanf(strings.TrimSpace(row[8]), "%f", new(float64)); v == 1 && err == nil {
				tmp, _ := strconv.ParseFloat(strings.TrimSpace(row[8]), 64)
				scoreNumerasi = &tmp
			}
		}

		s := &models.Student{
			NISN:            nisn,
			NIS:             nis,
			Name:            name,
			PasswordHash:    &defaultPassHash,
			IsFirstLogin:    true,
			Gender:          gender,
			BirthPlace:      birthPlace,
			BirthDate:       birthDate,
			CertificateLink: certificateLink,
			ScoreLiterasi:   scoreLiterasi,
			ScoreNumerasi:   scoreNumerasi,
		}

		err = models.CreateOrUpdateStudent(db, s)
		if err == nil {
			successCount++
		}
	}

	http.Redirect(w, r, "/admin/dashboard?success=csvimport&count="+strconv.Itoa(successCount), http.StatusSeeOther)
}

// Verify Captcha helper
func githubCaptchaVerify(id, value string) bool {
	return captcha.VerifyString(id, value)
}

// AdminCertificateUploadIndividual handles uploading a single PDF or setting a Drive link for a student
func AdminCertificateUploadIndividual(w http.ResponseWriter, r *http.Request, db *sql.DB, templates *models.Templates) {
	admin, _, err := GetLoggedAdminUser(r, db)
	if err != nil || admin == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	_ = r.ParseMultipartForm(5 << 20) // 5 MB limit
	studentID, _ := strconv.Atoi(r.FormValue("student_id"))
	uploadType := r.FormValue("upload_type") // "pdf" or "link"

	if uploadType == "link" {
		link := r.FormValue("certificate_link")
		err = models.UpdateCertificateLink(db, studentID, link)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("HX-Trigger", `{"showToast": {"message": "Link sertifikat berhasil diperbarui!", "type": "success"}, "close-modals": true}`)
	} else if uploadType == "pdf" {
		file, header, err := r.FormFile("certificate_file")
		if err != nil {
			w.Header().Set("HX-Trigger", `{"showToast": {"message": "Gagal membaca file PDF", "type": "error"}}`)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		defer file.Close()

		if !strings.HasSuffix(strings.ToLower(header.Filename), ".pdf") {
			w.Header().Set("HX-Trigger", `{"showToast": {"message": "Format file harus PDF!", "type": "error"}}`)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		uploadDir := "./static/uploads/certificates"
		_ = os.MkdirAll(uploadDir, 0755)

		// Get student info to use NISN as filename (optional but good practice)
		// Or just use the student ID. Let's get the student first.
		fp := models.FilterParams{Search: "", IsVerified: "all", IsGraduated: "all"}
		var nisn = fmt.Sprintf("student_%d", studentID)
		allStudents, _ := models.GetAllStudents(db, fp)
		for _, s := range allStudents {
			if s.ID == studentID {
				nisn = s.NISN
				break
			}
		}

		filename := nisn + ".pdf"
		outPath := filepath.Join(uploadDir, filename)
		outFile, err := os.Create(outPath)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		defer outFile.Close()
		_, _ = io.Copy(outFile, file)

		certLink := "/static/uploads/certificates/" + filename
		_ = models.UpdateCertificateLink(db, studentID, certLink)

		w.Header().Set("HX-Trigger", `{"showToast": {"message": "Sertifikat PDF berhasil diunggah!", "type": "success"}, "close-modals": true}`)
	}

	// Return updated graduation table component
	students, _ := models.GetAllStudents(db, models.FilterParams{IsVerified: "all", IsGraduated: "all"})
	templates.RenderPartial(w, "components/grad_table.html", map[string]interface{}{
		"Students": students,
	})
}

// AdminCertificateUploadBulk handles bulk PDF uploads, matching by filename (NISN.pdf)
func AdminCertificateUploadBulk(w http.ResponseWriter, r *http.Request, db *sql.DB, templates *models.Templates) {
	admin, _, err := GetLoggedAdminUser(r, db)
	if err != nil || admin == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	err = r.ParseMultipartForm(50 << 20) // 50 MB limit for bulk
	if err != nil {
		w.Header().Set("HX-Trigger", `{"showToast": {"message": "Ukuran file terlalu besar", "type": "error"}}`)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	files := r.MultipartForm.File["certificate_files"]
	if len(files) == 0 {
		w.Header().Set("HX-Trigger", `{"showToast": {"message": "Tidak ada file PDF yang diunggah", "type": "error"}}`)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	uploadDir := "./static/uploads/certificates"
	_ = os.MkdirAll(uploadDir, 0755)

	successCount := 0
	for _, fileHeader := range files {
		if !strings.HasSuffix(strings.ToLower(fileHeader.Filename), ".pdf") {
			continue
		}

		file, err := fileHeader.Open()
		if err != nil {
			continue
		}

		outPath := filepath.Join(uploadDir, fileHeader.Filename)
		outFile, err := os.Create(outPath)
		if err != nil {
			file.Close()
			continue
		}

		_, _ = io.Copy(outFile, file)
		outFile.Close()
		file.Close()

		// Extract NISN from filename (remove .pdf)
		nisn := strings.TrimSuffix(fileHeader.Filename, ".pdf")
		nisn = strings.TrimSuffix(nisn, ".PDF")
		certLink := "/static/uploads/certificates/" + fileHeader.Filename

		// Update DB
		err = models.UpdateCertificateLinkByNISN(db, nisn, certLink)
		if err == nil {
			successCount++
		}
	}

	msg := fmt.Sprintf("Berhasil mengunggah %d sertifikat secara massal!", successCount)
	w.Header().Set("HX-Trigger", `{"showToast": {"message": "`+msg+`", "type": "success"}, "close-modals": true}`)

	// Return updated graduation table component
	students, _ := models.GetAllStudents(db, models.FilterParams{IsVerified: "all", IsGraduated: "all"})
	templates.RenderPartial(w, "components/grad_table.html", map[string]interface{}{
		"Students": students,
	})
}
