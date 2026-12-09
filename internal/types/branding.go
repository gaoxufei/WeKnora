package types

import "time"

// Branding asset kinds. One row per kind; the platform currently stores
// a single image (the sidebar/login logo).
const (
	BrandingAssetKindLogo = "logo"
)

// BrandingAsset is a platform-wide binary asset, keyed by kind. Bytes are
// kept in the database (not the pluggable file backend) because the public
// branding endpoint must serve them before authentication and must behave
// the same for every storage provider.
type BrandingAsset struct {
	Kind        string    `gorm:"primaryKey;type:varchar(32)" json:"kind"`
	ContentType string    `gorm:"type:varchar(64);not null"   json:"content_type"`
	Data        []byte    `gorm:"not null"                    json:"-"`
	UpdatedAt   time.Time `gorm:"not null"                    json:"updated_at"`
}

// TableName pins the migration-created table name.
func (BrandingAsset) TableName() string {
	return "branding_assets"
}
