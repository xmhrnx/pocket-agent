// Package settings builds the settings overview from app state and actions.
package settings

import "github.com/mehran9675/pocket-agent/internal/store"

// Home provides the settings overview's data and actions without owning the app state.
type Home struct {
	Config *store.Settings

	ModelName, ModelProvider     string
	EngineSummary, SkillsSummary string
	CompressionSummary, Language string
	Version                      string
	InstalledModels, AgentCount  int
	MemoryCount, FontScaleIndex  int

	Navigate       func(string)
	SelectModel    func()
	SelectLanguage func()
	SetReasoning   func(bool)
	SetTheme       func(store.Theme)
	SetAccent      func(string)
	SetFontScale   func(float64)
	Export         func()
	DeleteAll      func()
}
