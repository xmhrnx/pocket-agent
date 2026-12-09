package app

import (
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/mehran9675/pocket-agent/internal/ui/settings"
	"github.com/mehran9675/pocket-agent/internal/ui/widgets"
	"github.com/xmhrnx/giode/v2"
)

func (a *App) settingsHome() widgets.El {
	name, provider := a.modelLabel(a.settings.DefaultModel)
	return settings.Home{
		Config:             a.settings,
		ModelName:          name,
		ModelProvider:      provider,
		EngineSummary:      engineSummary(a),
		SkillsSummary:      skillsSummary(a),
		CompressionSummary: compressionSummary(a),
		Language:           languageName(a.settings.Language),
		Version:            Version,
		InstalledModels:    len(a.models.Installed()),
		AgentCount:         len(a.agents),
		MemoryCount:        len(a.st.All()),
		FontScaleIndex:     fontScaleIdx(a.settings.FontScale),
		Navigate:           a.navigate,
		SelectModel:        a.openDefaultModelSheet,
		SelectLanguage:     a.openLanguageSheet,
		SetReasoning: func(on bool) {
			a.settings.ShowReasoning = on
			a.saveSettings()
		},
		SetTheme: func(theme store.Theme) {
			a.settings.Theme = theme
			a.saveSettings()
			a.Theme()
		},
		SetAccent: func(accent string) {
			a.settings.Accent = accent
			a.saveSettings()
			a.Theme()
		},
		SetFontScale: func(scale float64) {
			a.settings.FontScale = scale
			a.saveSettings()
			giode.InvalidateCaches()
		},
		Export:    a.exportAll,
		DeleteAll: a.confirmClearConversations,
	}.View()
}
