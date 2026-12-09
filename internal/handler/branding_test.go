package handler

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/gin-gonic/gin"
)

// minimal PNG header + payload; http.DetectContentType only needs the magic.
var testPNG = append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 13, 'I', 'H', 'D', 'R'}, bytes.Repeat([]byte{0}, 64)...)

type fakeBrandingRepo struct {
	asset  *types.BrandingAsset
	upsert int
	del    int
}

func (f *fakeBrandingRepo) Get(_ context.Context, kind string) (*types.BrandingAsset, error) {
	if f.asset == nil || f.asset.Kind != kind {
		return nil, nil
	}
	return f.asset, nil
}

func (f *fakeBrandingRepo) GetMeta(_ context.Context, kind string) (time.Time, bool, error) {
	if f.asset == nil || f.asset.Kind != kind {
		return time.Time{}, false, nil
	}
	return f.asset.UpdatedAt, true, nil
}

func (f *fakeBrandingRepo) Upsert(_ context.Context, asset *types.BrandingAsset) error {
	asset.UpdatedAt = time.Now()
	f.asset = asset
	f.upsert++
	return nil
}

func (f *fakeBrandingRepo) Delete(_ context.Context, _ string) error {
	f.asset = nil
	f.del++
	return nil
}

func uploadLogoRequest(t *testing.T, filename, contentType string, data []byte) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreatePart(map[string][]string{
		"Content-Disposition": {`form-data; name="file"; filename="` + filename + `"`},
		"Content-Type":        {contentType},
	})
	if err != nil {
		t.Fatalf("create part: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("write part: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/system/admin/branding/logo", &body)
	c.Request.Header.Set("Content-Type", writer.FormDataContentType())
	return c, recorder
}

func TestUploadBrandingLogoAcceptsPNG(t *testing.T) {
	repo := &fakeBrandingRepo{}
	h := &BrandingHandler{assets: repo}

	c, recorder := uploadLogoRequest(t, "logo.png", "image/png", testPNG)
	h.UploadLogo(c)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	if repo.upsert != 1 || repo.asset == nil {
		t.Fatalf("expected one upsert, got %d (asset=%v)", repo.upsert, repo.asset)
	}
	if repo.asset.ContentType != "image/png" {
		t.Fatalf("content type = %q", repo.asset.ContentType)
	}
}

func TestUploadBrandingLogoAcceptsSVG(t *testing.T) {
	repo := &fakeBrandingRepo{}
	h := &BrandingHandler{assets: repo}

	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><rect width="10" height="10"/></svg>`)
	c, recorder := uploadLogoRequest(t, "logo.svg", "image/svg+xml", svg)
	h.UploadLogo(c)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	if repo.asset.ContentType != "image/svg+xml" {
		t.Fatalf("content type = %q", repo.asset.ContentType)
	}
}

func TestUploadBrandingLogoRejectsNonImage(t *testing.T) {
	repo := &fakeBrandingRepo{}
	h := &BrandingHandler{assets: repo}

	c, recorder := uploadLogoRequest(t, "notes.txt", "text/plain", []byte("just text, not an image"))
	h.UploadLogo(c)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", recorder.Code)
	}
	if repo.upsert != 0 {
		t.Fatalf("rejected upload must not persist, upserts = %d", repo.upsert)
	}
}

func TestUploadBrandingLogoRejectsOversize(t *testing.T) {
	repo := &fakeBrandingRepo{}
	h := &BrandingHandler{assets: repo}

	oversize := append(append([]byte{}, testPNG...), bytes.Repeat([]byte{0}, maxBrandingLogoBytes)...)
	c, recorder := uploadLogoRequest(t, "big.png", "image/png", oversize)
	h.UploadLogo(c)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "2 MiB") {
		t.Fatalf("body = %s", recorder.Body.String())
	}
}

func TestGetLogoReturns404WithoutCustomLogo(t *testing.T) {
	h := &BrandingHandler{assets: &fakeBrandingRepo{}}

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/system/branding/logo", nil)
	h.GetLogo(c)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", recorder.Code)
	}
}

func TestGetLogoServesBytesAndETag(t *testing.T) {
	repo := &fakeBrandingRepo{asset: &types.BrandingAsset{
		Kind:        types.BrandingAssetKindLogo,
		ContentType: "image/png",
		Data:        testPNG,
		UpdatedAt:   time.Unix(1700000000, 0),
	}}
	h := &BrandingHandler{assets: repo}

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/system/branding/logo", nil)
	h.GetLogo(c)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if got := recorder.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("content type = %q", got)
	}
	if recorder.Header().Get("ETag") == "" {
		t.Fatal("expected ETag header")
	}
	if !bytes.Equal(recorder.Body.Bytes(), testPNG) {
		t.Fatal("body does not match stored bytes")
	}
}
