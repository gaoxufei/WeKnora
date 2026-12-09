package handler

import (
	"bytes"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/gin-gonic/gin"
)

const (
	// defaultAppName is the fallback shown when brand.app_name is unset.
	// Keep it in sync with the system-setting registry default.
	defaultAppName = "WeKnora"

	// maxBrandingLogoBytes caps the uploaded file. Logos are small; the
	// limit is generous enough for a 1024px PNG and keeps the row small
	// enough to serve anonymously on every first paint.
	maxBrandingLogoBytes = 2 << 20 // 2 MiB
)

// BrandingHandler serves the deployment's display name and logo. Reads are
// public (the login page and first paint run before authentication);
// mutations are restricted to system admins by the router.
type BrandingHandler struct {
	settings interfaces.SystemSettingService
	assets   interfaces.BrandingAssetRepository
}

func NewBrandingHandler(
	settings interfaces.SystemSettingService,
	assets interfaces.BrandingAssetRepository,
) *BrandingHandler {
	return &BrandingHandler{settings: settings, assets: assets}
}

type brandingResponse struct {
	AppName     string `json:"app_name"`
	HasLogo     bool   `json:"has_logo"`
	LogoVersion string `json:"logo_version,omitempty"`
}

// GetBranding godoc
// @Summary      获取应用品牌
// @Description  公开接口。返回应用名称以及是否配置了自定义 logo；logo_version 用于前端缓存失效。
// @Tags         系统
// @Produce      json
// @Success      200 {object} map[string]interface{}
// @Router       /system/branding [get]
func (h *BrandingHandler) GetBranding(c *gin.Context) {
	appName := defaultAppName
	if h.settings != nil {
		if v := strings.TrimSpace(h.settings.GetString(
			c.Request.Context(), "brand.app_name", "WEKNORA_APP_NAME", defaultAppName,
		)); v != "" {
			appName = v
		}
	}
	payload := brandingResponse{AppName: appName}
	if h.assets != nil {
		updatedAt, exists, err := h.assets.GetMeta(c.Request.Context(), types.BrandingAssetKindLogo)
		if err == nil && exists {
			payload.HasLogo = true
			payload.LogoVersion = strconv.FormatInt(updatedAt.UnixNano(), 10)
		}
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success", "data": payload})
}

// GetLogo godoc
// @Summary      获取应用 logo
// @Description  公开接口。返回自定义 logo 的原始字节；未配置时返回 404，前端回退到内置资源。
// @Tags         系统
// @Produce      image/png
// @Success      200 {file} binary
// @Failure      404 {object} map[string]interface{}
// @Router       /system/branding/logo [get]
func (h *BrandingHandler) GetLogo(c *gin.Context) {
	if h.assets == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no logo configured"})
		return
	}
	asset, err := h.assets.Get(c.Request.Context(), types.BrandingAssetKindLogo)
	if err != nil {
		logger.Errorf(c.Request.Context(), "[branding] read logo: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read logo"})
		return
	}
	if asset == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no logo configured"})
		return
	}

	etag := `"` + strconv.FormatInt(asset.UpdatedAt.UnixNano(), 10) + `"`
	if match := c.GetHeader("If-None-Match"); match == etag {
		c.Status(http.StatusNotModified)
		return
	}
	c.Header("ETag", etag)
	c.Header("Cache-Control", "public, max-age=300")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, asset.ContentType, asset.Data)
}

// UploadLogo godoc
// @Summary      上传应用 logo
// @Description  系统管理员接口。multipart 字段 file，支持 PNG/JPEG/WebP/SVG，最大 2 MiB。
// @Tags         系统管理
// @Accept       multipart/form-data
// @Param        file formData file true "Logo 图片"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} map[string]interface{}
// @Router       /system/admin/branding/logo [post]
func (h *BrandingHandler) UploadLogo(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBrandingLogoBytes+1<<10)

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing file field"})
		return
	}
	if fileHeader.Size > maxBrandingLogoBytes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "logo exceeds 2 MiB"})
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot read uploaded file"})
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxBrandingLogoBytes+1))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot read uploaded file"})
		return
	}
	if len(data) > maxBrandingLogoBytes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "logo exceeds 2 MiB"})
		return
	}
	contentType, ok := detectLogoContentType(data)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported image type; use PNG, JPEG, WebP or SVG"})
		return
	}

	if h.assets == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "branding storage unavailable"})
		return
	}
	asset := &types.BrandingAsset{
		Kind:        types.BrandingAssetKindLogo,
		ContentType: contentType,
		Data:        data,
	}
	if err := h.assets.Upsert(c.Request.Context(), asset); err != nil {
		logger.Errorf(c.Request.Context(), "[branding] save logo: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save logo"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": gin.H{
			"has_logo":     true,
			"logo_version": strconv.FormatInt(asset.UpdatedAt.UnixNano(), 10),
		},
	})
}

// DeleteLogo godoc
// @Summary      删除应用 logo
// @Description  系统管理员接口。删除后恢复为内置 logo。
// @Tags         系统管理
// @Success      200 {object} map[string]interface{}
// @Router       /system/admin/branding/logo [delete]
func (h *BrandingHandler) DeleteLogo(c *gin.Context) {
	if h.assets == nil {
		c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success"})
		return
	}
	if err := h.assets.Delete(c.Request.Context(), types.BrandingAssetKindLogo); err != nil {
		logger.Errorf(c.Request.Context(), "[branding] delete logo: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete logo"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "success"})
}

// detectLogoContentType sniffs the bytes and returns the canonical MIME
// type. SVG is detected separately because http.DetectContentType reports
// XML/plain text for it.
func detectLogoContentType(data []byte) (string, bool) {
	if len(data) == 0 {
		return "", false
	}
	if isSVG(data) {
		return "image/svg+xml", true
	}
	detected := http.DetectContentType(data)
	switch detected {
	case "image/png", "image/jpeg", "image/webp", "image/gif":
		return detected, true
	default:
		return "", false
	}
}

func isSVG(data []byte) bool {
	head := bytes.TrimSpace(data)
	if !bytes.HasPrefix(head, []byte("<")) {
		return false
	}
	limit := len(head)
	if limit > 1024 {
		limit = 1024
	}
	return bytes.Contains(bytes.ToLower(head[:limit]), []byte("<svg"))
}
