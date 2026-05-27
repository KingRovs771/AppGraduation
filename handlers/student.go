package handlers

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"announce_tka_gra/models"
)

// formatBirthDateID formats a time.Time as Indonesian date string
// e.g. "14 Maret 2011"
func formatBirthDateID(t time.Time) string {
	monthsID := map[string]string{
		"January":   "Januari",
		"February":  "Februari",
		"March":     "Maret",
		"April":     "April",
		"May":       "Mei",
		"June":      "Juni",
		"July":      "Juli",
		"August":    "Agustus",
		"September": "September",
		"October":   "Oktober",
		"November":  "November",
		"December":  "Desember",
	}
	english := t.Format("02 January 2006")
	for en, id := range monthsID {
		english = strings.Replace(english, en, id, 1)
	}
	return english
}

// Helper to get student session
func GetLoggedStudent(r *http.Request, db *sql.DB) (*models.Student, string, error) {
	cookie, err := r.Cookie("student_session")
	if err != nil {
		return nil, "", nil
	}

	SessionMutex.RLock()
	studentID, exists := StudentSessions[cookie.Value]
	SessionMutex.RUnlock()

	if !exists {
		return nil, "", nil
	}

	student, err := models.GetStudentByID(db, studentID)
	if err != nil {
		return nil, "", err
	}

	return student, cookie.Value, nil
}

// StudentVerifyView renders student profile verification dashboard
func StudentVerifyView(w http.ResponseWriter, r *http.Request, db *sql.DB, templates *models.Templates) {
	student, _, err := GetLoggedStudent(r, db)
	if err != nil || student == nil {
		http.Redirect(w, r, "/student/login?target=verify", http.StatusSeeOther)
		return
	}

	data := map[string]interface{}{
		"Student":            student,
		"IsStudentLogged":    true,
		"StudentName":        student.Name,
		"FormattedBirthDate": formatBirthDateID(student.BirthDate),
	}

	templates.Render(w, "student/verify.html", data)
}

// StudentVerifyAction processes HTMX student verification request
func StudentVerifyAction(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	student, _, err := GetLoggedStudent(r, db)
	if err != nil || student == nil {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("Tidak diotorisasi"))
		return
	}

	// Update verification status in DB
	err = models.SetVerificationStatus(db, student.ID, true)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("Gagal memproses verifikasi"))
		return
	}

	// Send HTMX trigger header for custom toast notification on client-side
	w.Header().Set("HX-Trigger", `{"showToast": {"message": "Biodata Anda berhasil divalidasi dan diverifikasi!", "type": "success"}}`)
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)

	// Return swapped badge along with Out-Of-Band (OOB) swap for buttons container
	html := `
		<span class="inline-flex items-center px-4 py-1.5 rounded-full text-xs font-bold bg-accent-emerald/10 text-emerald-300 border border-accent-emerald/30 shadow-sm shadow-accent-emerald/10">
			<svg class="w-4 h-4 mr-1.5 text-accent-emerald" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
			TERVERIFIKASI
		</span>
		
		<div id="action-container" hx-swap-oob="true" class="border-t border-white/5 pt-6 flex flex-col sm:flex-row justify-between items-center gap-4">
			<div class="text-xs text-gray-500 max-w-md font-medium text-center sm:text-left leading-relaxed">
				*Apabila terdapat kesalahan pada data di atas, silakan hubungi operator tata usaha sekolah untuk perbaikan data.
			</div>
			<button disabled class="btn-glass opacity-60 cursor-not-allowed py-3 px-8 text-sm flex-shrink-0 w-full sm:w-auto text-center flex items-center justify-center space-x-2">
				<svg class="w-5 h-5 text-accent-emerald" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"></path></svg>
				<span>Selesai Diverifikasi</span>
			</button>
		</div>
	`
	_, _ = w.Write([]byte(html))
}

// StudentAnnounceView renders countdown flip clock or graduation check hub
func StudentAnnounceView(w http.ResponseWriter, r *http.Request, db *sql.DB, templates *models.Templates) {
	// 1. Check countdown schedule
	countdownTime, err := models.GetCountdownTime(db)
	if err != nil {
		countdownTime = time.Now().Add(24 * time.Hour) // fallback
	}

	isTimeUp := time.Now().After(countdownTime)

	// If countdown is active, show timer immediately without authentication required
	if !isTimeUp {
		data := map[string]interface{}{
			"IsTimeUp":        false,
			"TargetTimeStr":   countdownTime.Format(time.RFC3339),
			"IsStudentLogged": false,
		}
		templates.Render(w, "student/announce.html", data)
		return
	}

	// 2. If countdown has completed, authentication is required
	student, _, err := GetLoggedStudent(r, db)
	if err != nil || student == nil {
		// Redirect to student login with announcement target parameter
		http.Redirect(w, r, "/student/login?target=announce", http.StatusSeeOther)
		return
	}

	data := map[string]interface{}{
		"IsTimeUp":           true,
		"Student":            student,
		"IsStudentLogged":    true,
		"StudentName":        student.Name,
		"TargetTimeStr":      countdownTime.Format(time.RFC3339),
		"FormattedBirthDate": formatBirthDateID(student.BirthDate),
	}

	templates.Render(w, "student/announce.html", data)
}

// StudentTwibbonView renders twibbon editor workspace
func StudentTwibbonView(w http.ResponseWriter, r *http.Request, db *sql.DB, templates *models.Templates) {
	student, _, err := GetLoggedStudent(r, db)
	if err != nil || student == nil {
		http.Redirect(w, r, "/student/login?target=announce", http.StatusSeeOther)
		return
	}

	// Students who are NOT graduated should not access this editor
	if student.GraduationStatus != 1 {
		http.Redirect(w, r, "/student/announce", http.StatusSeeOther)
		return
	}

	// Fetch active twibbon frame file path
	twibbonPath, err := models.GetTwibbonPath(db)
	if err != nil {
		twibbonPath = "/static/img/twibbon_default.png"
	}

	data := map[string]interface{}{
		"Student":         student,
		"IsStudentLogged": true,
		"StudentName":     student.Name,
		"TwibbonPath":     twibbonPath,
	}

	templates.Render(w, "student/twibbon.html", data)
}

// StudentLoginAction handles the authentication POST request for NISN/Password
func StudentLoginAction(w http.ResponseWriter, r *http.Request, db *sql.DB, templates *models.Templates) {
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Gagal mengolah data form", http.StatusBadRequest)
		return
	}

	nisn := r.FormValue("nisn")
	password := r.FormValue("password")
	target := r.FormValue("target")

	student, err := models.GetStudentByNISN(db, nisn)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	var authSuccess bool = false

	if student != nil {
		if student.IsFirstLogin {
			// If it's the first login, check against NIS or the default password
			if password == student.NIS || password == "sukowati162*" {
				authSuccess = true
			}
		} else {
			// If not first login, check against the stored password hash
			if student.PasswordHash != nil {
				authSuccess = models.CheckPasswordHash(password, *student.PasswordHash)
			}
		}
	}

	if !authSuccess {
		// Invalid credentials
		data := map[string]interface{}{
			"Error":  "Nomor NISN atau NIS/Password salah! Silakan coba lagi atau hubungi operator.",
			"Target": target,
			"NISN":   nisn,
		}
		templates.Render(w, "student/login.html", data)
		return
	}

	// Store session in memory
	token := GenerateSecureToken()
	SessionMutex.Lock()
	StudentSessions[token] = student.ID
	studentSessionExpiry[token] = time.Now().Add(studentSessionTTL)
	SessionMutex.Unlock()

	// Write session cookie
	cookie := &http.Cookie{
		Name:     "student_session",
		Value:    token,
		Path:     "/",
		Expires:  time.Now().Add(studentSessionTTL),
		HttpOnly: true,
		Secure:   false,
	}
	http.SetCookie(w, cookie)

	// Redirect based on target
	if target == "verify" {
		http.Redirect(w, r, "/student/verify", http.StatusSeeOther)
	} else {
		http.Redirect(w, r, "/student/announce", http.StatusSeeOther)
	}
}

// StudentLogoutAction logs out the student
func StudentLogoutAction(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("student_session")
	if err == nil {
		SessionMutex.Lock()
		delete(StudentSessions, cookie.Value)
		SessionMutex.Unlock()
	}

	ClearSessionCookie(w, "student_session")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// StudentChangePasswordAction processes HTMX student password change request
func StudentChangePasswordAction(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	student, _, err := GetLoggedStudent(r, db)
	if err != nil || student == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	err = r.ParseForm()
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	newPassword := r.FormValue("new_password")
	if len(newPassword) < 6 {
		w.Header().Set("HX-Trigger", `{"showToast": {"message": "Password minimal 6 karakter!", "type": "error"}}`)
		w.WriteHeader(http.StatusOK)
		return
	}

	err = models.UpdateStudentPassword(db, student.ID, newPassword)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// Tell frontend to dispatch password-changed event to close the modal
	w.Header().Set("HX-Trigger", `{"password-changed": true}`)
	w.WriteHeader(http.StatusOK)
}
