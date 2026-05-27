package main

import (
	"database/sql"
	"net/http"
	"strings"

	"announce_tka_gra/handlers"
	"announce_tka_gra/models"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// SetupRouter creates and configures the HTTP routes
func SetupRouter(db *sql.DB, templates *models.Templates) *chi.Mux {
	r := chi.NewRouter()

	// Standard middlewares
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// File Server for static assets
	FileServer(r, "/static", http.Dir("./static"))

	// PUBLIC PORTAL HOME
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		// Detect if anyone is logged in to show context in navbar
		var isAdminLogged = false
		var isStudentLogged = false
		var name = ""

		admin, _, _ := handlers.GetLoggedAdminUser(r, db)
		if admin != nil {
			isAdminLogged = true
			name = admin.Name
		} else {
			student, _, _ := handlers.GetLoggedStudent(r, db)
			if student != nil {
				isStudentLogged = true
				name = student.Name
			}
		}

		data := map[string]interface{}{
			"IsAdminLogged":   isAdminLogged,
			"IsStudentLogged": isStudentLogged,
			"StudentName":     name,
		}
		templates.Render(w, "index.html", data)
	})

	// CAPTCHA ROUTINES
	r.Get("/captcha", handlers.ServeCaptchaImage)
	r.Get("/admin/captcha/reload", handlers.ReloadCaptcha)

	// ADMIN LOGIN & AUTH
	r.Get("/admin/login", func(w http.ResponseWriter, r *http.Request) {
		handlers.AdminLoginView(w, r, templates)
	})
	r.Post("/admin/login", func(w http.ResponseWriter, r *http.Request) {
		handlers.AdminLoginAction(w, r, db, templates)
	})
	r.Get("/admin/logout", handlers.AdminLogoutAction)

	// PROTECTED ADMIN DASHBOARD
	r.Route("/admin", func(adminMux chi.Router) {
		adminMux.Use(AdminAuthMiddleware(db))

		adminMux.Get("/dashboard", func(w http.ResponseWriter, r *http.Request) {
			handlers.AdminDashboardView(w, r, db, templates)
		})
		adminMux.Post("/profile/update", func(w http.ResponseWriter, r *http.Request) {
			handlers.AdminProfileUpdate(w, r, db)
		})
		adminMux.Post("/profile/password", func(w http.ResponseWriter, r *http.Request) {
			handlers.AdminPasswordUpdate(w, r, db)
		})
		adminMux.Get("/students/list", func(w http.ResponseWriter, r *http.Request) {
			handlers.AdminStudentsList(w, r, db, templates)
		})
		adminMux.Post("/students/verify/reset", func(w http.ResponseWriter, r *http.Request) {
			handlers.AdminVerifyReset(w, r, db, templates)
		})
		adminMux.Post("/students/reset-password", func(w http.ResponseWriter, r *http.Request) {
			handlers.AdminResetStudentPassword(w, r, db)
		})
		adminMux.Post("/students/graduate/toggle", func(w http.ResponseWriter, r *http.Request) {
			handlers.AdminGraduateToggle(w, r, db, templates)
		})
		adminMux.Post("/students/graduate/bulk", func(w http.ResponseWriter, r *http.Request) {
			handlers.AdminGraduateBulk(w, r, db, templates)
		})
		adminMux.Post("/settings/countdown", func(w http.ResponseWriter, r *http.Request) {
			handlers.AdminSettingsCountdown(w, r, db)
		})
		adminMux.Post("/settings/twibbon", func(w http.ResponseWriter, r *http.Request) {
			handlers.AdminSettingsTwibbon(w, r, db)
		})
		adminMux.Post("/students/upload", func(w http.ResponseWriter, r *http.Request) {
			handlers.AdminStudentsUpload(w, r, db)
		})
		adminMux.Post("/students/certificate/upload", func(w http.ResponseWriter, r *http.Request) {
			handlers.AdminCertificateUploadIndividual(w, r, db, templates)
		})
		adminMux.Post("/students/certificate/upload-bulk", func(w http.ResponseWriter, r *http.Request) {
			handlers.AdminCertificateUploadBulk(w, r, db, templates)
		})
	})

	// STUDENT LOGIN & AUTH
	r.Get("/student/login", func(w http.ResponseWriter, r *http.Request) {
		handlers.StudentLoginView(w, r, templates)
	})
	r.Post("/student/login", func(w http.ResponseWriter, r *http.Request) {
		handlers.StudentLoginAction(w, r, db, templates)
	})
	r.Get("/student/logout", handlers.StudentLogoutAction)

	// PROTECTED STUDENT PORTAL
	r.Route("/student", func(studMux chi.Router) {
		studMux.Use(StudentAuthMiddleware(db))

		studMux.Get("/verify", func(w http.ResponseWriter, r *http.Request) {
			handlers.StudentVerifyView(w, r, db, templates)
		})
		studMux.Post("/verify", func(w http.ResponseWriter, r *http.Request) {
			handlers.StudentVerifyAction(w, r, db)
		})
		studMux.Post("/change-password", func(w http.ResponseWriter, r *http.Request) {
			handlers.StudentChangePasswordAction(w, r, db)
		})
		studMux.Get("/announce", func(w http.ResponseWriter, r *http.Request) {
			handlers.StudentAnnounceView(w, r, db, templates)
		})
		studMux.Get("/twibbon", func(w http.ResponseWriter, r *http.Request) {
			handlers.StudentTwibbonView(w, r, db, templates)
		})
	})

	return r
}

// AdminAuthMiddleware blocks unauthenticated requests to /admin/*
func AdminAuthMiddleware(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			admin, _, err := handlers.GetLoggedAdminUser(r, db)
			if err != nil || admin == nil {
				http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// StudentAuthMiddleware blocks unauthenticated requests to /student/*
func StudentAuthMiddleware(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Note: StudentAnnounceView handles its own countdown check first.
			// However, other subroutes of /student/ are protected.
			if r.URL.Path == "/student/announce" {
				// We let the announce view handle it since countdown is public
				next.ServeHTTP(w, r)
				return
			}

			student, _, err := handlers.GetLoggedStudent(r, db)
			if err != nil || student == nil {
				http.Redirect(w, r, "/student/login", http.StatusSeeOther)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// FileServer conveniently mounts a physical folder path as a static router path
func FileServer(r chi.Router, path string, root http.FileSystem) {
	if strings.ContainsAny(path, "{}*") {
		panic("FileServer does not permit URL parameters.")
	}

	fs := http.StripPrefix(path, http.FileServer(root))

	if path != "/" && path[len(path)-1] != '/' {
		r.Get(path, http.RedirectHandler(path+"/", http.StatusMovedPermanently).ServeHTTP)
		path += "/"
	}
	path += "*"

	r.Get(path, func(w http.ResponseWriter, r *http.Request) {
		fs.ServeHTTP(w, r)
	})
}
