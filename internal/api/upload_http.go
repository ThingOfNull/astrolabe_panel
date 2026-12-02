package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	"astrolabe/internal/core/upload"
	"astrolabe/internal/store"
)

// maxUploadMultipartBody allows wallpaper (32 MiB) plus multipart overhead.
const maxUploadMultipartBody = int64(upload.MaxWallpaperBytes + (1 << 20))

func registerUploadRoutes(r *gin.Engine, u *upload.Uploader, st *store.Store) {
	if u == nil {
		return
	}
	api := r.Group("/api")
	api.POST("/upload", handleUploadPost(u))
	api.GET("/upload", handleUploadList(u, st))
	api.DELETE("/upload", handleUploadDelete(u))
}

func handleUploadPost(u *upload.Uploader) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadMultipartBody)

		fh, err := c.FormFile("file")
		if err != nil {
			if isMultipartBodyTooLarge(err) {
				c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "request body too large"})
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing multipart file field \"file\""})
			return
		}

		kind := strings.TrimSpace(c.PostForm("kind"))
		if kind == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing kind"})
			return
		}

		maxB, ok := upload.MaxBytesForKind(kind)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("unknown kind %q", kind)})
			return
		}

		orig := filepath.Base(fh.Filename)
		if orig == "" || orig == "." || orig == ".." || strings.Contains(orig, "\x00") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid file name"})
			return
		}

		if err := upload.ValidateKindMIME(kind, fh.Header.Get("Content-Type")); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if fh.Size > int64(maxB) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"error": fmt.Sprintf("file too large for kind (limit %d MiB)", maxB/(1<<20)),
			})
			return
		}

		src, err := fh.Open()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "open upload failed"})
			return
		}
		defer func() {
			_ = src.Close()
		}()

		data, err := io.ReadAll(io.LimitReader(src, int64(maxB)+1))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "read file failed"})
			return
		}
		if len(data) > maxB {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"error": fmt.Sprintf("file too large for kind (limit %d MiB)", maxB/(1<<20)),
			})
			return
		}

		name, err := u.SaveLimited(orig, data, maxB)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Wallpaper kind: pre-compute the Aero glass tint so the SPA can apply
		// it on first paint without downsampling the image client-side.
		// Errors here are non-fatal — the upload still succeeds.
		resp := gin.H{"name": name, "url": "/uploads/" + name}
		if kind == "wallpaper" {
			if tint, ok := extractWallpaperTint(data); ok {
				resp["tint"] = tint
			}
		}
		c.JSON(http.StatusOK, resp)
	}
}

func isMultipartBodyTooLarge(err error) bool {
	return err != nil && strings.Contains(err.Error(), "http: request body too large")
}

func handleUploadList(u *upload.Uploader, st *store.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		metas, err := u.ListDetailed()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		usedBy := map[string][]string{}
		if st != nil {
			if b, err := st.GetBoard(c.Request.Context(), store.DefaultBoardID); err == nil && b != nil {
				wp := strings.TrimSpace(b.Wallpaper)
				if strings.HasPrefix(wp, "/uploads/") {
					name := strings.TrimPrefix(wp, "/uploads/")
					usedBy[name] = append(usedBy[name], "wallpaper")
				}
			}
			if widgets, err := st.ListWidgets(c.Request.Context(), store.DefaultBoardID); err == nil {
				for _, w := range widgets {
					if w.IconType == store.IconTypeInternal && w.IconValue != "" {
						name := filepath.Base(w.IconValue)
						label := fmt.Sprintf("#%d (%s)", w.ID, w.Type)
						var cfg struct {
							Title string `json:"title"`
						}
						if len(w.Config) > 0 && json.Unmarshal(w.Config, &cfg) == nil && cfg.Title != "" {
							label = cfg.Title
						}
						usedBy[name] = append(usedBy[name], label)
					}
				}
			}
		}
		items := make([]gin.H, 0, len(metas))
		for _, m := range metas {
			refs := usedBy[m.Name]
			items = append(items, gin.H{
				"name":     m.Name,
				"url":      "/uploads/" + m.Name,
				"size":     m.Size,
				"mod_time": m.ModTime,
				"in_use":   len(refs) > 0,
				"used_by":  refs,
			})
		}
		c.JSON(http.StatusOK, gin.H{"items": items})
	}
}

func handleUploadDelete(u *upload.Uploader) gin.HandlerFunc {
	return func(c *gin.Context) {
		name := strings.TrimSpace(c.Query("name"))
		if name == "" || filepath.Base(name) != name || strings.Contains(name, "\x00") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid name query"})
			return
		}
		if err := u.Delete(name); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}
