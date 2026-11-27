package server

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestHealthCheck(t *testing.T) {
	srv := New(Config{})
	router := srv.Routes()

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var data map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &data); err != nil {
		t.Fatalf("failed to parse json response: %v", err)
	}

	if data["status"] != "ok" {
		t.Errorf("expected status 'ok', got %v", data["status"])
	}
}

func TestConvertEndpoint(t *testing.T) {
	srv := New(Config{})
	router := srv.Routes()

	// Create a dummy 30x30 test image in-memory
	img := image.NewRGBA(image.Rect(0, 0, 30, 30))
	for y := 0; y < 30; y++ {
		for x := 0; x < 30; x++ {
			if x > 15 {
				img.Set(x, y, color.White)
			} else {
				img.Set(x, y, color.Black)
			}
		}
	}

	var imgBuf bytes.Buffer
	if err := png.Encode(&imgBuf, img); err != nil {
		t.Fatalf("failed to encode test png: %v", err)
	}

	// Prepare multipart form
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("image", "test.png")
	if err != nil {
		t.Fatalf("failed to create form file: %v", err)
	}
	if _, err := io.Copy(part, &imgBuf); err != nil {
		t.Fatalf("failed to copy image bytes: %v", err)
	}
	_ = writer.WriteField("width", "40")
	_ = writer.WriteField("mode", "patterns")
	_ = writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/convert", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp ConvertResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal convert response: %v", err)
	}

	if resp.ASCII == "" {
		t.Errorf("expected non-empty ASCII art")
	}
	if resp.Width != 40 {
		t.Errorf("expected width 40, got %d", resp.Width)
	}
}

func TestASCIIToImageEndpoint(t *testing.T) {
	srv := New(Config{})
	router := srv.Routes()

	payload := map[string]string{
		"ascii":  "###\n###\n###",
		"format": "png",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/ascii-to-image", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	if rec.Header().Get("Content-Type") != "image/png" {
		t.Errorf("expected content-type image/png, got %s", rec.Header().Get("Content-Type"))
	}

	// Verify it decodes back into a valid PNG
	_, err := png.Decode(rec.Body)
	if err != nil {
		t.Fatalf("failed to decode rendered png response: %v", err)
	}
}

func TestSampleEndpoint(t *testing.T) {
	// Sample endpoint fallback test
	srv := New(Config{SamplePath: "nonexistent.png"})
	router := srv.Routes()

	req := httptest.NewRequest(http.MethodGet, "/api/sample", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal sample response: %v", err)
	}

	if resp["ascii"] == "" {
		t.Errorf("expected non-empty ascii in sample")
	}
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
