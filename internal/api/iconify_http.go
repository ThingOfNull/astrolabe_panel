package api

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"astrolabe/internal/core/iconify"
)

// registerIconifyRoutes exposes cached HTTP endpoints for Iconify icons:
//   - GET /api/iconify/svg/:prefix/:name -> SVG file (with local disk cache)
//   - GET /api/iconify/:file             -> Iconify JSON API (<prefix>.json?icons=...)
//     compatible with @iconify/vue's addAPIProvider.
func registerIconifyRoutes(r *gin.Engine, p *iconify.Proxy) {
	if r == nil || p == nil {
		return
	}
	g := r.Group("/api/iconify")
	g.GET("/svg/:prefix/:name", func(c *gin.Context) {
		prefix := strings.TrimSpace(c.Param("prefix"))
		name := strings.TrimSuffix(strings.TrimSpace(c.Param("name")), ".svg")
		svg, err := p.GetSVG(c.Request.Context(), prefix+":"+name)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.Header("Cache-Control", "public, max-age=86400")
		c.Data(http.StatusOK, "image/svg+xml; charset=utf-8", svg)
	})
	g.GET("/:file", func(c *gin.Context) {
		file := strings.TrimSpace(c.Param("file"))
		if !strings.HasSuffix(file, ".json") {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		prefix := strings.TrimSuffix(file, ".json")
		icons := strings.TrimSpace(c.Query("icons"))
		if icons == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "icons query parameter required"})
			return
		}
		buf, err := p.GetIconSetJSON(c.Request.Context(), prefix, icons)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.Header("Cache-Control", "public, max-age=86400")
		c.Data(http.StatusOK, "application/json; charset=utf-8", buf)
	})
}
