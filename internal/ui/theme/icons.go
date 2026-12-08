package theme

import (
	"github.com/mehran9675/pocket-agent/assets"
	"github.com/xmhrnx/giode/v2"
)

// RegisterIcons loads the embedded icon set.
func RegisterIcons() error {
	return giode.RegisterIconsFS(assets.Icons, "icons")
}
