package server

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ascii-art/internal/ascii"
	artImage "ascii-art/internal/image"
	"ascii-art/internal/output"
)

// Config holds the HTTP server settings.
type Config struct {
	Port       int
	WebFS      embed.FS
	SamplePath string
}

// Server encapsulates the ASCII art web server.
type Server struct {
	cfg        Config
	sampleData []byte
}

// New creates a new Server instance.
func New(cfg Config) *Server {
	return &Server{cfg: cfg}
}

// Routes sets up the HTTP router.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	// Static & UI assets
	webContent, err := fs.Sub(s.cfg.WebFS, "web")
	if err != nil {
		log.Printf("Warning: failed to sub web fs: %v", err)
	} else {
		fileServer := http.FileServer(http.FS(webContent))
		mux.Handle("/", fileServer)
	}

	// API Endpoints
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/convert", s.handleConvert)
	mux.HandleFunc("/api/ascii-to-image", s.handleASCIIToImage)
	mux.HandleFunc("/api/sample", s.handleSample)
	mux.HandleFunc("/api/sample-image", s.handleSampleImage)

	return withCORS(withLogging(mux))
}

// Start begins listening on the configured port.
func (s *Server) Start() error {
	addr := fmt.Sprintf(":%d", s.cfg.Port)
	log.Printf("==================================================")
	log.Printf("  ASCII Art Generator Web Server")
	log.Printf("  Running on: http://localhost:%d", s.cfg.Port)
	log.Printf("  Health check: http://localhost:%d/healthz", s.cfg.Port)
	log.Printf("==================================================")

	httpServer := &http.Server{
		Addr:         addr,
		Handler:      s.Routes(),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	return httpServer.ListenAndServe()
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":    "ok",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"service":   "ascii-art-generator",
		"version":   "1.0.0",
	})
}

type ConvertResponse struct {
	ASCII          string `json:"ascii"`
	Width          int    `json:"width"`
	Height         int    `json:"height"`
	CharCount      int    `json:"char_count"`
	LineCount      int    `json:"line_count"`
	Mode           string `json:"mode"`
	ProcessingTime string `json:"processing_time"`
}

func (s *Server) handleConvert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed. Use POST.", http.StatusMethodNotAllowed)
		return
	}

	start := time.Now()

	// Max 20MB upload
	if err := r.ParseMultipartForm(20 << 20); err != nil {
		http.Error(w, fmt.Sprintf("Failed to parse form: %v", err), http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "Missing 'image' file in multipart form", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Options
	widthStr := r.FormValue("width")
	width := 100
	if widthStr != "" {
		if val, err := strconv.Atoi(widthStr); err == nil && val > 0 && val <= 2500 {
			width = val
		}
	}

	mode := strings.ToLower(r.FormValue("mode"))
	if mode != "density" {
		mode = "patterns" // default
	}

	charset := r.FormValue("charset")
	if charset == "" {
		charset = ascii.DefaultCharset
	}

	invert := r.FormValue("invert") == "true" || r.FormValue("invert") == "1"

	// Decode image
	img, err := artImage.Decode(file)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to decode image (%s): %v", header.Filename, err), http.StatusBadRequest)
		return
	}

	var artText string
	var targetWidth, targetHeight int
	if mode == "density" {
		targetWidth, targetHeight = artImage.CalculateDimensions(img, width)
		resized := artImage.Resize(img, targetWidth, targetHeight)
		gray := artImage.GrayScaleInvert(resized, invert)
		artText = ascii.Convert(gray, charset)
	} else {
		// In pattern matching mode, each character matches a 3x3 pixel region.
		// To produce exactly `width` ASCII characters per line, the image width is scaled by 3.
		targetWidth, targetHeight = artImage.CalculateDimensions(img, width*3)
		resized := artImage.Resize(img, targetWidth, targetHeight)
		gray := artImage.GrayScaleInvert(resized, invert)
		artText = ascii.ConvertWithPatterns(gray)
	}

	lines := strings.Split(strings.TrimRight(artText, "\r\n"), "\n")
	lineCount := len(lines)
	charCount := len(artText)
	actualLineWidth := width
	if len(lines) > 0 && len(lines[0]) > 0 {
		actualLineWidth = len(lines[0])
	}

	resp := ConvertResponse{
		ASCII:          artText,
		Width:          actualLineWidth,
		Height:         targetHeight,
		CharCount:      charCount,
		LineCount:      lineCount,
		Mode:           mode,
		ProcessingTime: time.Since(start).String(),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

type ASCIIToImageRequest struct {
	ASCII  string `json:"ascii"`
	Format string `json:"format"`
}

func (s *Server) handleASCIIToImage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed. Use POST.", http.StatusMethodNotAllowed)
		return
	}

	var asciiArt string
	var format string

	contentType := r.Header.Get("Content-Type")
	if strings.Contains(contentType, "application/json") {
		var req ASCIIToImageRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, fmt.Sprintf("Invalid JSON: %v", err), http.StatusBadRequest)
			return
		}
		asciiArt = req.ASCII
		format = req.Format
	} else {
		// Form or multipart
		_ = r.ParseMultipartForm(10 << 20)
		asciiArt = r.FormValue("ascii")
		format = r.FormValue("format")

		// Also support uploaded ascii text file
		if asciiArt == "" {
			if file, _, err := r.FormFile("ascii_file"); err == nil {
				defer file.Close()
				data, err := io.ReadAll(file)
				if err == nil {
					asciiArt = string(data)
				}
			}
		}
	}

	if strings.TrimSpace(asciiArt) == "" {
		http.Error(w, "ASCII art text cannot be empty", http.StatusBadRequest)
		return
	}

	if format == "" {
		format = "png"
	}
	format = strings.ToLower(format)
	if format != "png" && format != "jpeg" && format != "jpg" {
		format = "png"
	}

	renderedImg, err := output.RenderASCII(asciiArt)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to render ASCII to image: %v", err), http.StatusInternalServerError)
		return
	}

	var buf bytes.Buffer
	if err := output.EncodeImage(&buf, renderedImg, format); err != nil {
		http.Error(w, fmt.Sprintf("Failed to encode image: %v", err), http.StatusInternalServerError)
		return
	}

	mime := "image/png"
	filename := "ascii-art.png"
	if format == "jpeg" || format == "jpg" {
		mime = "image/jpeg"
		filename = "ascii-art.jpg"
	}

	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", filename))
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
	_, _ = w.Write(buf.Bytes())
}

func (s *Server) handleSample(w http.ResponseWriter, r *http.Request) {
	width := 100
	if widthStr := r.URL.Query().Get("width"); widthStr != "" {
		if val, err := strconv.Atoi(widthStr); err == nil && val > 0 && val <= 2500 {
			width = val
		}
	}

	img, err := artImage.Load(s.cfg.SamplePath)
	if err != nil {
		// Return fallback demo text
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ascii": "    /\\_____/\\\n   /  o   o  \\\n  ( ==  ^  == )\n   )         (\n  (           )\n ( (  )   (  ) )\n(__(__)___(__)__)",
			"name":  "Cute Cat Sample",
		})
		return
	}

	targetWidth, targetHeight := artImage.CalculateDimensions(img, width*3)
	resized := artImage.Resize(img, targetWidth, targetHeight)
	gray := artImage.GrayScale(resized)
	artText := ascii.ConvertWithPatterns(gray)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ascii":  artText,
		"width":  width,
		"height": targetHeight / 3,
		"name":   "sample.PNG",
	})
}

func (s *Server) handleSampleImage(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, s.cfg.SamplePath)
}

// Middleware
func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t0 := time.Now()
		next.ServeHTTP(w, r)
		// Avoid logging asset requests excessively
		if strings.HasPrefix(r.URL.Path, "/api") || r.URL.Path == "/" || r.URL.Path == "/healthz" {
			log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(t0))
		}
	})
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
