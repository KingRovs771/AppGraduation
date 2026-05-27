package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"sync"
	"time"

	"announce_tka_gra/models"

	"github.com/dchest/captcha"
)

// Session Manager (Thread-Safe In-Memory with TTL)
var (
	AdminSessions   = make(map[string]int)
	StudentSessions = make(map[string]int)
	SessionMutex    sync.RWMutex
	// TTL maps: token -> expiry time
	adminSessionExpiry   = make(map[string]time.Time)
	studentSessionExpiry = make(map[string]time.Time)
)

// SessionTTL — how long sessions live (matches cookie expiry)
const adminSessionTTL = 4 * time.Hour
const studentSessionTTL = 2 * time.Hour

// StartSessionCleaner runs a background goroutine that removes expired sessions
// every 30 minutes, preventing unbounded memory growth (BUG-02 fix)
func StartSessionCleaner() {
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		SessionMutex.Lock()
		for token, expiry := range adminSessionExpiry {
			if now.After(expiry) {
				delete(AdminSessions, token)
				delete(adminSessionExpiry, token)
			}
		}
		for token, expiry := range studentSessionExpiry {
			if now.After(expiry) {
				delete(StudentSessions, token)
				delete(studentSessionExpiry, token)
			}
		}
		SessionMutex.Unlock()
	}
}

// GenerateSecureToken creates a cryptographically secure random token
func GenerateSecureToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// AdminLoginView renders the admin login screen
func AdminLoginView(w http.ResponseWriter, r *http.Request, templates *models.Templates) {
	// If already logged in, redirect to dashboard
	cookie, err := r.Cookie("admin_session")
	if err == nil {
		SessionMutex.RLock()
		_, exists := AdminSessions[cookie.Value]
		SessionMutex.RUnlock()
		if exists {
			http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
			return
		}
	}

	// Generate fresh Captcha ID
	captchaID := captcha.New()

	data := map[string]interface{}{
		"CaptchaID":      captchaID,
		"IsAdminLogged":  false,
		"IsStudentLogged": false,
	}

	templates.Render(w, "login_admin.html", data)
}

// StudentLoginView renders the student login screen
func StudentLoginView(w http.ResponseWriter, r *http.Request, templates *models.Templates) {
	target := r.URL.Query().Get("target")
	if target != "verify" && target != "announce" {
		target = "verify" // default target
	}

	// If already logged in, redirect appropriately
	cookie, err := r.Cookie("student_session")
	if err == nil {
		SessionMutex.RLock()
		_, exists := StudentSessions[cookie.Value]
		SessionMutex.RUnlock()
		if exists {
			if target == "verify" {
				http.Redirect(w, r, "/student/verify", http.StatusSeeOther)
			} else {
				http.Redirect(w, r, "/student/announce", http.StatusSeeOther)
			}
			return
		}
	}

	data := map[string]interface{}{
		"Target":          target,
		"IsAdminLogged":  false,
		"IsStudentLogged": false,
	}

	templates.Render(w, "student/login.html", data)
}

// ClearSessionCookie deletes the named cookie from the client
func ClearSessionCookie(w http.ResponseWriter, cookieName string) {
	cookie := &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   false, // set true in production SSL environment
	}
	http.SetCookie(w, cookie)
}
