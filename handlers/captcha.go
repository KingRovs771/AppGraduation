package handlers

import (
	"bytes"
	"net/http"

	"github.com/dchest/captcha"
)

// ServeCaptchaImage serves the captcha image as PNG directly from the captcha ID in path
func ServeCaptchaImage(w http.ResponseWriter, r *http.Request) {
	captchaID := r.URL.Query().Get("id")
	if captchaID == "" {
		http.Error(w, "Missing Captcha ID", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	var buf bytes.Buffer
	// Generate visual captcha (width: 200, height: 75)
	err := captcha.WriteImage(&buf, captchaID, 200, 75)
	if err != nil {
		http.Error(w, "Failed to render captcha image", http.StatusInternalServerError)
		return
	}

	_, _ = w.Write(buf.Bytes())
}

// ReloadCaptcha generates a new captcha ID and returns an HTML fragment for HTMX to reload
func ReloadCaptcha(w http.ResponseWriter, r *http.Request) {
	newID := captcha.New()
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)

	// Return an HTMX fragment that replaces the captcha image and the hidden input
	html := `
		<div id="captcha-container" class="flex items-center space-x-3 mt-1">
			<img src="/captcha?id=` + newID + `" alt="Captcha" class="rounded-lg border border-purple-500/20 bg-black/40 h-12 shadow-inner" id="captcha-img" />
			<button type="button" 
					hx-get="/admin/captcha/reload" 
					hx-target="#captcha-container" 
					hx-swap="outerHTML" 
					class="p-2.5 rounded-lg border border-white/10 hover:border-purple-500/50 bg-white/5 hover:bg-purple-500/10 text-purple-300 hover:text-white transition duration-200" 
					title="Muat Ulang Captcha">
				<svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5 animate-pulse" fill="none" viewBox="0 0 24 24" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 1121.21 7.89M9 11l3-3 3 3m-3-3v12" />
				</svg>
			</button>
			<input type="hidden" name="captcha_id" value="` + newID + `" />
		</div>
	`
	_, _ = w.Write([]byte(html))
}
