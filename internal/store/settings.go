package store

import (
	"github.com/mehran9675/pocket-agent/internal/llm"
	"github.com/mehran9675/pocket-agent/internal/local"
	"github.com/mehran9675/pocket-agent/internal/tools"
)

// Settings are the app preferences.
type Settings struct {
	Theme        Theme              `json:"theme"`
	Accent       string             `json:"accent"`
	DefaultModel ModelRef           `json:"defaultModel"`
	Providers    []*ProviderConfig  `json:"providers"`
	Search       tools.SearchConfig `json:"search"`
	// ChatTools are the tools offered in plain chat.
	ChatTools []string `json:"chatTools"`
	// AutoApprove lists tools allowed to run without asking.
	AutoApprove   map[string]bool `json:"autoApprove"`
	MemoryEnabled bool            `json:"memoryEnabled"`
	Instructions  string          `json:"instructions"`
	ShowReasoning bool            `json:"showReasoning"`
	// FrameTimes shows Giode's frame time counter (from the next launch).
	FrameTimes bool `json:"frameTimes,omitempty"`
	// Folders group conversations in the sidebar, in display order.
	Folders []*Folder `json:"folders,omitempty"`
	// Thinking is the level new chats start with: the last one chosen.
	Thinking   llm.Thinking      `json:"thinking,omitempty"`
	Local      LocalSettings     `json:"local"`
	MCPServers []tools.MCPServer `json:"mcpServers"`
	// DisabledSkills names installed skills turned off; new ones start on.
	DisabledSkills []string `json:"disabledSkills,omitempty"`
	// Onboarded is set once the welcome flow finished.
	Onboarded bool    `json:"onboarded"`
	FontScale float64 `json:"fontScale,omitempty"`
	// Compression summarizes earlier context once it passes a limit.
	Compression Compression `json:"compression"`
	// Prompts are rewritten system prompts by ID; see agent.PromptDefs.
	Prompts map[string]string `json:"prompts,omitempty"`
	// SSHHosts are the computers the Terminal and agents reach over SSH.
	SSHHosts []SSHHost `json:"sshHosts,omitempty"`
	// Version counts the one-time upgrades applied to saved settings.
	Version int `json:"version,omitempty"`
	// Language is the UI locale, "" for the system's.
	Language string `json:"language,omitempty"`
}

// DefaultSettings are used on first launch.
func DefaultSettings() *Settings {
	return &Settings{
		Theme:         ThemeDark,
		Accent:        "indigo",
		Search:        tools.SearchConfig{Engine: tools.SearchDuckDuckGo},
		ChatTools:     []string{tools.ToolCalculator, tools.ToolCurrentDatetime, tools.ToolRunJavaScript, tools.ToolReadAttachment, tools.ToolRemember, tools.ToolForget},
		AutoApprove:   map[string]bool{},
		Version:       settingsVersion,
		Compression:   Compression{Enabled: true, CloudLimit: DefaultCloudLimit},
		MemoryEnabled: true,
		ShowReasoning: true,
		Local:         LocalSettings{ContextSize: 4096, GPULayers: -1, Temperature: 0.7, MaxTokens: 0, Sampling: local.DefaultGenParams()},
	}
}

// Provider returns the configured provider with id.
func (s *Settings) Provider(id string) *ProviderConfig {
	for _, p := range s.Providers {
		if p.ID == id {
			return p
		}
	}
	return nil
}
