// Package models renders the model picker without owning app navigation or settings.
package models

import (
	"github.com/mehran9675/pocket-agent/internal/local"
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/mehran9675/pocket-agent/internal/ui/widgets"
)

// Picker is the model sheet's presentation state. Its actions are supplied by the app.
type Picker struct {
	Search          widgets.El
	Settings        *store.Settings
	Refreshing      map[string]bool
	Current         func() store.ModelRef
	Installed       func() []local.Installed
	EngineAvailable func() bool
	EngineSupported func() bool
	Choose          func(store.ModelRef)
	OpenProviders   func()
	OpenLibrary     func()

	provider string
}
