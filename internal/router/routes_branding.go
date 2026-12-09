package router

import (
	"github.com/Tencent/WeKnora/internal/handler"
	"github.com/gin-gonic/gin"
)

// RegisterBrandingRoutes wires the public branding reads (name + logo) and
// the admin-only logo mutations. The two GETs are also listed in
// middleware.noAuthAPI so the global Auth middleware lets anonymous
// first-paint requests through.
func RegisterBrandingRoutes(r *gin.RouterGroup, h *handler.BrandingHandler, g *rbacGuards) {
	if h == nil {
		return
	}
	r.GET("/system/branding", h.GetBranding)
	r.GET("/system/branding/logo", h.GetLogo)

	admin := r.Group("/system/admin/branding", g.SystemAdmin())
	admin.POST("/logo", h.UploadLogo)
	admin.DELETE("/logo", h.DeleteLogo)
}
