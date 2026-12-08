package theme

import (
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/xmhrnx/giode/v2"
)

// SystemPrefersDark asks the platform for its color scheme, defaulting
// to dark when it can't tell.
func SystemPrefersDark() bool {
	dark, err := giode.SystemDarkMode()
	if err != nil {
		return true
	}
	return dark
}

// ApplyTheme sets the tokens and giode's palette for theme and accent.
func ApplyTheme(th store.Theme, accentID string) {
	a := accentByID(accentID)
	dark := th == store.ThemeDark || (th == "system" && SystemPrefersDark())
	if dark { //nolint:dupl // the dark and light palettes are data of the same shape
		T = Tokens{
			Bg: "#0c0d10", Sidebar: "#101115", Surface: "#15171c", Surface2: "#1b1e24", Elevated: "#1a1c22",
			Border: "#24272e", BorderStrong: "#33373f",
			Text: "#eceef2", Text2: "#b4b9c3", Muted: "#7d8390", Faint: "#565b66",
			Primary: a.Dark, PrimaryText: a.Dark, OnPrimary: a.OnDark,
			Success: "#3ccf91", Warning: "#f5b544", Danger: "#f87171", Info: "#60a5fa",
			UserBubble: "#1d2027", CodeBg: "#111317", CodeBorder: "#23262d",
			Scrim: "#000000a6", Shadow: "#00000080", Dark: true,
		}
		T.Hover, T.Pressed = Mix("#ffffff", T.Sidebar, 0.055), Mix("#ffffff", T.Sidebar, 0.09)
	} else { //nolint:dupl // the dark and light palettes are data of the same shape
		T = Tokens{
			Bg: "#ffffff", Sidebar: "#f7f7f8", Surface: "#f4f5f7", Surface2: "#eef0f3", Elevated: "#ffffff",
			Border: "#e4e6ea", BorderStrong: "#d3d6dc",
			Text: "#111318", Text2: "#3f4551", Muted: "#6e7480", Faint: "#a2a7b0",
			Primary: a.Light, PrimaryText: a.Light, OnPrimary: a.OnLight,
			Success: "#16a34a", Warning: "#c2740c", Danger: "#dc2626", Info: "#2563eb",
			UserBubble: "#f0f1f4", CodeBg: "#f6f7f9", CodeBorder: "#e4e6ea",
			Scrim: "#0f111566", Shadow: "#1018281f", Dark: false,
		}
		T.Hover, T.Pressed = Mix("#0f1115", T.Sidebar, 0.05), Mix("#0f1115", T.Sidebar, 0.09)
	}
	// Hover, Pressed and the soft fills are opaque mixes, set above and
	// here.
	T.PrimarySoft = Mix(T.Primary, T.Surface, 0.14)
	T.SuccessSoft = Mix(T.Success, T.Surface, 0.12)
	T.WarningSoft = Mix(T.Warning, T.Surface, 0.10)
	T.DangerSoft = Mix(T.Danger, T.Surface, 0.10)
	p := giode.Palette{
		Primary: T.Primary, Secondary: T.Text2, Background: T.Bg, Surface: T.Surface2, Text: T.Text,
		Border: T.Border, OnPrimary: T.OnPrimary, Muted: T.Muted, Accent: T.Primary,
		Success: T.Success, Warning: T.Warning, Danger: T.Danger, Info: T.Info,
	}
	mode := giode.ModeLight
	if dark {
		mode = giode.ModeDark
	}
	giode.SetPalette(mode, p)
	giode.SetMode(mode)
	giode.InvalidateCaches()
}
