package adapter

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DictumMortuum/servus-extapi/pkg/config"
	"github.com/gin-gonic/gin"
)

func TestValidateBucket(t *testing.T) {
	orig := config.Cfg.Minio.AllowedBuckets
	defer func() { config.Cfg.Minio.AllowedBuckets = orig }()

	config.Cfg.Minio.AllowedBuckets = ""
	if b, _, err := validateBucket("uploads"); err != nil || b != "uploads" {
		t.Fatalf("expected uploads to be valid, got %q, %v", b, err)
	}
	for _, bad := range []string{"", "ab", "UPPER", "bad_bucket", "-leading", "trailing-", "../etc"} {
		if _, status, err := validateBucket(bad); err == nil || status != http.StatusBadRequest {
			t.Errorf("expected 400 for bad bucket %q, got status=%d err=%v", bad, status, err)
		}
	}

	config.Cfg.Minio.AllowedBuckets = "uploads, audio-files"
	if _, _, err := validateBucket("audio-files"); err != nil {
		t.Fatalf("expected audio-files to be allowed, got %v", err)
	}
	if _, status, err := validateBucket("screenshots"); err == nil || status != http.StatusForbidden {
		t.Errorf("expected 403 for disallowed bucket, got status=%d err=%v", status, err)
	}
}

func TestFilesRoutesRegistration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	g := r.Group("/rest")
	FilesRoutes(g)

	// Invalid bucket on public GET should return 400 (confirms route registered without conflict).
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/rest/files/BAD_BUCKET/some/file.mp3", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestSanitizeFolder(t *testing.T) {
	cases := map[string]string{
		"":                    "",
		"images":              "images",
		"/images/avatars/":    "images/avatars",
		"../etc/passwd":       "etc/passwd",
		"my folder/mp3 files": "my_folder/mp3_files",
	}
	for in, want := range cases {
		if got := sanitizeFolder(in); got != want {
			t.Errorf("sanitizeFolder(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSanitizeKey(t *testing.T) {
	if got, err := sanitizeKey("/images/abc-test.png"); err != nil || got != "images/abc-test.png" {
		t.Fatalf("unexpected result: %q, %v", got, err)
	}
	for _, bad := range []string{"", "/", "../secret.txt", "a/../b", `a\b`} {
		if _, err := sanitizeKey(bad); err == nil {
			t.Errorf("expected error for bad key %q", bad)
		}
	}
}

func TestBuildObjectKey(t *testing.T) {
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)

	k1, err := buildObjectKey("", "my song.mp3", now)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(k1, "2026/12/22/") || !strings.HasSuffix(k1, "-my_song.mp3") {
		t.Errorf("unexpected default key: %q", k1)
	}

	k2, err := buildObjectKey("audio/podcast", "ep01.mp3", now)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(k2, "audio/podcast/") || !strings.HasSuffix(k2, "-ep01.mp3") {
		t.Errorf("unexpected folder key: %q", k2)
	}
}

func TestDetectContentType(t *testing.T) {
	if got := detectContentType("track.mp3", "", nil); !strings.HasPrefix(got, "audio/") {
		t.Errorf("expected audio/* for mp3, got %q", got)
	}
	if got := detectContentType("photo.png", "", nil); got != "image/png" {
		t.Errorf("expected image/png, got %q", got)
	}
	if got := detectContentType("blob", "audio/mpeg", nil); got != "audio/mpeg" {
		t.Errorf("expected audio/mpeg from header, got %q", got)
	}
}
