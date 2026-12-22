package adapter

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/DictumMortuum/servus-extapi/pkg/config"
	"github.com/DictumMortuum/servus-extapi/pkg/middleware"
	pkgminio "github.com/DictumMortuum/servus-extapi/pkg/minio"
	"github.com/gin-gonic/gin"
	minio "github.com/minio/minio-go/v7"
)

const (
	defaultUploadsBucket = "uploads"
	maxUploadBytes       = 50 << 20 // 50 MiB
)

var (
	unsafeFilenameChars = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)
	validBucketName     = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$`)
)

type FileUploadResponse struct {
	Key         string `json:"key"`
	Bucket      string `json:"bucket"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
	URL         string `json:"url"`
}

type FileListItem struct {
	Key          string    `json:"key"`
	Bucket       string    `json:"bucket"`
	Size         int64     `json:"size"`
	ContentType  string    `json:"content_type,omitempty"`
	LastModified time.Time `json:"last_modified"`
	URL          string    `json:"url"`
}

func validateBucket(raw string) (string, int, error) {
	bucket := strings.TrimSpace(raw)
	if !validBucketName.MatchString(bucket) {
		return "", http.StatusBadRequest, errors.New("invalid bucket name (use 3-63 lowercase letters, digits, or hyphens)")
	}
	if allowed := strings.TrimSpace(config.Cfg.Minio.AllowedBuckets); allowed != "" {
		for _, item := range strings.Split(allowed, ",") {
			if strings.TrimSpace(item) == bucket {
				return bucket, 0, nil
			}
		}
		return "", http.StatusForbidden, errors.New("bucket not allowed")
	}
	return bucket, 0, nil
}

// FilesRoutes registers MinIO-backed file upload, listing, serving, and deletion endpoints under /rest/files/:bucket.
func FilesRoutes(g *gin.RouterGroup) {
	files := g.Group("/files")
	files.POST("/:bucket", middleware.AdminOrFilesAPIKeyAuth(), UploadFile)
	files.GET("/:bucket", middleware.AdminOrFilesAPIKeyAuth(), ListFiles)
	files.GET("/:bucket/*key", ServeFile)
	files.DELETE("/:bucket/*key", middleware.AdminOrFilesAPIKeyAuth(), DeleteFile)
}

func sanitizeSegment(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "\\", "/")
	s = path.Base(s)
	if s == "." || s == "/" || s == ".." {
		return ""
	}
	s = unsafeFilenameChars.ReplaceAllString(s, "_")
	s = strings.Trim(s, "._")
	return s
}

func sanitizeFolder(folder string) string {
	folder = strings.TrimSpace(strings.ReplaceAll(folder, "\\", "/"))
	if folder == "" {
		return ""
	}
	parts := strings.Split(folder, "/")
	clean := make([]string, 0, len(parts))
	for _, p := range parts {
		seg := sanitizeSegment(p)
		if seg != "" {
			clean = append(clean, seg)
		}
	}
	return strings.Join(clean, "/")
}

func sanitizeKey(raw string) (string, error) {
	k := strings.TrimPrefix(strings.TrimSpace(raw), "/")
	if k == "" {
		return "", errors.New("empty file key")
	}
	if strings.Contains(k, "..") || strings.Contains(k, "\\") {
		return "", errors.New("invalid file key")
	}
	cleaned := path.Clean(k)
	if cleaned == "." || cleaned == "/" || strings.HasPrefix(cleaned, "../") {
		return "", errors.New("invalid file key")
	}
	return cleaned, nil
}

func buildObjectKey(folder, filename string, now time.Time) (string, error) {
	base := sanitizeSegment(filename)
	if base == "" {
		base = "file"
	}

	var rnd [8]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return "", err
	}
	id := hex.EncodeToString(rnd[:])

	prefix := sanitizeFolder(folder)
	if prefix == "" {
		prefix = now.UTC().Format("2006/01/02")
	}

	return fmt.Sprintf("%s/%s-%s", prefix, id, base), nil
}

func detectContentType(filename, headerType string, head []byte) string {
	if ext := strings.ToLower(filepath.Ext(filename)); ext != "" {
		if byExt := mime.TypeByExtension(ext); byExt != "" {
			return byExt
		}
	}
	headerType = strings.TrimSpace(headerType)
	if headerType != "" && headerType != "application/octet-stream" {
		return headerType
	}
	if len(head) > 0 {
		return http.DetectContentType(head)
	}
	return "application/octet-stream"
}

func ensureBucket(ctx context.Context, client *minio.Client, bucket string) error {
	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		return err
	}
	if !exists {
		return client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})
	}
	return nil
}

func UploadFile(c *gin.Context) {
	bucket, status, err := validateBucket(c.Param("bucket"))
	if err != nil {
		c.AbortWithStatusJSON(status, gin.H{"error": err.Error()})
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadBytes+1<<20)

	fh, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{
				"error": fmt.Sprintf("file too large (max %d MiB)", maxUploadBytes>>20),
			})
			return
		}
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "missing multipart form field 'file'"})
		return
	}

	if fh.Size > maxUploadBytes {
		c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{
			"error": fmt.Sprintf("file too large (max %d MiB)", maxUploadBytes>>20),
		})
		return
	}

	src, err := fh.Open()
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer src.Close()

	// Sniff first 512 bytes for accurate Content-Type detection, then rewind.
	sniff := make([]byte, 512)
	n, _ := io.ReadFull(src, sniff)
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	contentType := detectContentType(fh.Filename, fh.Header.Get("Content-Type"), sniff[:n])
	key, err := buildObjectKey(c.PostForm("folder"), fh.Filename, time.Now())
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	client, err := pkgminio.Init()
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	if err := ensureBucket(ctx, client, bucket); err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	info, err := client.PutObject(ctx, bucket, key, src, fh.Size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, FileUploadResponse{
		Key:         key,
		Bucket:      bucket,
		Filename:    fh.Filename,
		ContentType: contentType,
		Size:        info.Size,
		URL:         "/rest/files/" + bucket + "/" + key,
	})
}

func ServeFile(c *gin.Context) {
	bucket, status, err := validateBucket(c.Param("bucket"))
	if err != nil {
		c.AbortWithStatusJSON(status, gin.H{"error": err.Error()})
		return
	}

	key, err := sanitizeKey(c.Param("key"))
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	client, err := pkgminio.Init()
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	obj, err := client.GetObject(ctx, bucket, key, minio.GetObjectOptions{})
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer obj.Close()

	info, err := obj.Stat()
	if err != nil {
		resp := minio.ToErrorResponse(err)
		if resp.Code == "NoSuchKey" || resp.Code == "NoSuchBucket" || resp.StatusCode == http.StatusNotFound {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "file not found"})
			return
		}
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	contentType := info.ContentType
	if contentType == "" || contentType == "application/octet-stream" {
		if byExt := mime.TypeByExtension(strings.ToLower(filepath.Ext(key))); byExt != "" {
			contentType = byExt
		}
	}
	if contentType != "" {
		c.Header("Content-Type", contentType)
	}
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	if info.ETag != "" {
		c.Header("ETag", `"`+strings.Trim(info.ETag, `"`)+`"`)
	}
	if c.Query("download") == "1" || c.Query("download") == "true" {
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, path.Base(key)))
	}

	// http.ServeContent supports HTTP Range requests (needed for MP3/audio/video seeking).
	http.ServeContent(c.Writer, c.Request, path.Base(key), info.LastModified, obj)
}

func ListFiles(c *gin.Context) {
	bucket, status, err := validateBucket(c.Param("bucket"))
	if err != nil {
		c.AbortWithStatusJSON(status, gin.H{"error": err.Error()})
		return
	}

	prefix := sanitizeFolder(c.Query("prefix"))

	client, err := pkgminio.Init()
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !exists {
		c.JSON(http.StatusOK, []FileListItem{})
		return
	}

	items := make([]FileListItem, 0)
	for obj := range client.ListObjects(ctx, bucket, minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: true,
	}) {
		if obj.Err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": obj.Err.Error()})
			return
		}
		items = append(items, FileListItem{
			Key:          obj.Key,
			Bucket:       bucket,
			Size:         obj.Size,
			ContentType:  obj.ContentType,
			LastModified: obj.LastModified,
			URL:          "/rest/files/" + bucket + "/" + obj.Key,
		})
	}

	c.JSON(http.StatusOK, items)
}

func DeleteFile(c *gin.Context) {
	bucket, status, err := validateBucket(c.Param("bucket"))
	if err != nil {
		c.AbortWithStatusJSON(status, gin.H{"error": err.Error()})
		return
	}

	key, err := sanitizeKey(c.Param("key"))
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	client, err := pkgminio.Init()
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := client.RemoveObject(c.Request.Context(), bucket, key, minio.RemoveObjectOptions{}); err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"deleted": key, "bucket": bucket})
}
