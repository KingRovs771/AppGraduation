package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"net/http"
	"os"
	"time"

	"announce_tka_gra/handlers"
	"announce_tka_gra/models"
)

func main() {
	log.Println("Starting TKA GRADA Portal...")

	// 1. Initialize MySQL Database Connection
	err := InitDB()
	if err != nil {
		log.Fatalf("Database initialization failed: %v\n\n💡 Petunjuk: Pastikan MySQL Anda berjalan dan database 'announce_tka_gra' telah dibuat, atau inisialisasi menggunakan berkas 'schema.sql'.", err)
	}
	defer DB.Close()

	// 2. Seed Default Administrator (if none exists)
	seedAdminUser()

	// 3. Generate Default Twibbon Design Image (programmatic premium gradient overlay)
	generateDefaultTwibbon()

	// 4. Start session cleanup goroutine (BUG-02: prevent memory leak from expired sessions)
	go handlers.StartSessionCleaner()

	// 5. Compile HTML Templates Cache
	templates, err := models.LoadTemplates()
	if err != nil {
		log.Fatalf("Failed to compile HTML templates: %v", err)
	}

	// 6. Mount Router
	router := SetupRouter(DB, templates)

	// 7. Start Web Server
	port := getEnv("PORT", "8080")
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Server listening dynamically on: http://localhost:%s\n", port)
	err = server.ListenAndServe()
	if err != nil {
		log.Fatalf("Server stopped with error: %v", err)
	}
}

// seedAdminUser automatically populates a default admin if the admin table is empty
func seedAdminUser() {
	var count int
	err := DB.QueryRow("SELECT COUNT(*) FROM admins").Scan(&count)
	if err != nil {
		log.Printf("Warning: Failed to check admins count: %v", err)
		return
	}

	if count == 0 {
		defaultEmail := "admin@sekolah.sch.id"
		defaultPass := "admin123"
		defaultName := "Operator Utama"

		err = models.CreateAdmin(DB, defaultEmail, defaultPass, defaultName)
		if err != nil {
			log.Printf("Failed to seed default admin user: %v", err)
		} else {
			log.Println("==========================================================")
			log.Println("⚡ SEEDER: Default Admin User Created Successfully!")
			log.Printf("📧 Email    : %s\n", defaultEmail)
			log.Println("🔑 Password : [tersembunyi — lihat kode sumber untuk default]")
			log.Println("==========================================================")
		}
	}
}

// generateDefaultTwibbon creates a high-res PNG frame with a neon gradient border & transparent center programmatically
func generateDefaultTwibbon() {
	path := "./static/img/twibbon_default.png"
	if _, err := os.Stat(path); err == nil {
		return // File already exists
	}

	log.Println("Generating premium default Twibbon layout programmatically...")
	_ = os.MkdirAll("./static/img", 0755)

	img := image.NewRGBA(image.Rect(0, 0, 800, 800))

	// Render beautiful transparent canvas with cyan-purple glowing outer border
	for y := 0; y < 800; y++ {
		for x := 0; x < 800; x++ {
			// Frame: border thickness = 65px
			if x < 65 || x > 735 || y < 65 || y > 735 {
				// Outer glow: dynamic diagonal gradient (purple/indigo to cyan)
				r := uint8(139 - (x * 133 / 800))
				g := uint8(92 + (y * 90 / 800))
				b := uint8(246 - (y * 64 / 800))
				img.Set(x, y, color.RGBA{r, g, b, 255})
			} else if x < 68 || x > 732 || y < 68 || y > 732 {
				// Inner divider boundary: frosted white glow separator
				img.Set(x, y, color.RGBA{255, 255, 255, 180})
			} else {
				// Center center cutout: 100% transparent to place student photos
				img.Set(x, y, color.Transparent)
			}
		}
	}

	// Write PNG file
	f, err := os.Create(path)
	if err != nil {
		log.Printf("Warning: Failed to create twibbon default file: %v", err)
		return
	}
	defer f.Close()

	err = png.Encode(f, img)
	if err != nil {
		log.Printf("Warning: Failed to compile twibbon PNG: %v", err)
	} else {
		log.Println("Premium default Twibbon PNG generated at: ./static/img/twibbon_default.png")
	}
}
