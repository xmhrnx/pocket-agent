package app

import (
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/mehran9675/pocket-agent/internal/local"
	"github.com/mehran9675/pocket-agent/internal/skills"
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/mehran9675/pocket-agent/internal/tools"
	"github.com/mehran9675/pocket-agent/internal/ui/widgets"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/device"
	"github.com/xmhrnx/giode/v2/system/notification"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
)

// New wires the app around a Giode window and the data directory.
func New(win *giode.App, st *store.Store) *App {
	a := &App{
		win:            win,
		st:             st,
		settings:       st.LoadSettings(),
		convs:          st.LoadConversations(),
		agents:         st.LoadAgents(),
		runs:           map[string]*runState{},
		mcp:            map[string]*tools.MCPClient{},
		mcpTools:       map[string][]*tools.Tool{},
		mcpStatus:      map[string]string{},
		expanded:       map[string]bool{},
		inputs:         map[string]*input.Input{},
		scrolls:        map[string]*scroll.Scroll{},
		refresh:        map[string]bool{},
		providerStatus: map[string]string{},
		providerOK:     map[string]bool{},
		hfFiles:        map[string][]local.HFFile{},
		ram:            device.Get().TotalRAM,
	}
	a.draft = draft{mode: store.ModeChat, depth: store.DepthStandard, model: a.settings.DefaultModel}
	a.models = local.NewStore(st.ModelsDir())
	a.skills = skills.Open(filepath.Join(st.Dir(), "skills"))
	a.models.OnChange = func() { win.Post(func() {}) }
	a.runtime = local.NewRuntime(filepath.Join(st.Dir(), "engine"), os.Getenv("POCKET_AGENT_ENGINE_MANIFEST"))
	a.runtime.OnChange = func() { win.Post(func() {}) }
	if lib := os.Getenv("POCKET_AGENT_ENGINE"); lib != "" {
		a.runtime.UseLocal(lib)
	}
	a.engine = local.NewEngine(a.runtime)
	a.checkEngine()
	a.localProv = &local.Provider{
		Engine: a.engine,
		Store:  a.models,
		Options: func() (local.LoadOptions, local.GenParams) {
			ls := a.settings.Local
			return ls.LoadOptions(), ls.GenParams()
		},
		OnLoad: func(model string, loading bool) {
			win.Post(func() {
				if loading {
					a.loadingLLM = model
				} else {
					a.loadingLLM = ""
				}
			})
		},
	}
	a.toasts = giode.Toaster().Placement(giode.ToastTopCenter).Duration(3 * time.Second).Max(2)
	a.composer = newComposer(a)
	a.chat = newChatView(a)
	a.sidebar = newSidebar(a)
	a.drawer = giode.Drawer(&a.drawerOpen, giode.SideLeft, 300, a.sidebarDrawerView, widgets.St{Background: "transparent", Padding: giode.UniformInset(0)}).
		// The left-edge swipe is Android's Back gesture; iOS has none.
		SwipeToOpen(runtime.GOOS == "ios")
	a.ensureDefaultModel()
	a.connectMCP()
	// Before the window runs: a response may be what started the app.
	_ = notification.Listen(win, func(r notification.Response) {
		win.Post(func() { a.notificationResponse(r) })
	})
	return a
}
