// Package app is Pocket Agent's interface, built with Giode: a responsive
// shell (drawer on phones, sidebar on tablets, sidebar and inspector on
// wide iPads), the chat, agent and research views, the model library and
// settings. Each view lives in its own file; shared components are in
// package widgets and design tokens in theme.
package app

import (
	"context"
	"sync"
	"sync/atomic"

	"github.com/mehran9675/pocket-agent/internal/local"
	"github.com/mehran9675/pocket-agent/internal/skills"
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/mehran9675/pocket-agent/internal/term"
	"github.com/mehran9675/pocket-agent/internal/tools"
	"github.com/mehran9675/pocket-agent/internal/ui/sheets"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/drawer"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
	"github.com/xmhrnx/giode/v2/ui/components/sheet"
	"github.com/xmhrnx/giode/v2/ui/components/zoom"
)

// Version is the app version shown in About.
const Version = "1.0.0"

// App is the whole application state. Everything here is read and
// written on the UI goroutine; background work hands results back with
// Post.
type App struct {
	win *giode.App
	st  *store.Store

	settings *store.Settings
	convs    []*store.Conversation
	agents   []*store.Agent
	current  *store.Conversation
	draft    draft

	runs map[string]*runState
	// inBackground is set while the app is off screen; localRuns and
	// releaseAwake track keeping the device awake during runs.
	inBackground atomic.Bool
	localRuns    int
	releaseAwake func()

	engine     local.Engine
	runtime    *local.Runtime
	models     *local.Store
	localProv  *local.Provider
	loadingLLM string
	ram        uint64

	mcp       map[string]*tools.MCPClient
	mcpTools  map[string][]*tools.Tool
	mcpStatus map[string]string

	skills *skills.Library

	// images caches the pictures shown in replies and the viewer;
	// textCache how their text splits into rows.
	images    imageCache
	textCache map[string]*textPartsEntry
	// viewer is the image the full-screen viewer shows; viewerZoom its
	// pinch-zoom state.
	viewer     viewerState
	viewerZoom *zoom.Zoom

	// terms are the open terminal sessions; known the trusted SSH host
	// keys.
	terms    []*termTab
	nextTerm int
	known    *term.KnownHosts
	hostKeys map[string]*bool // host editors' key toggles
	sshPub   *string          // the app's public SSH key, once read

	// inspectorList is the workspace listing the inspector shows;
	// viewed the file the file viewer shows.
	inspectorList fileList
	viewed        viewedFile

	// navigation: "" is the chat; other routes are pages.
	route   string
	history []string

	drawerOpen   bool
	drawer       *drawer.Drawer
	sheet        *sheetSpec
	sheetOpen    bool
	sheetPanel   *sheets.Sheet
	confirmOpen  bool
	confirmPanel *sheet.Sheet
	confirm      *confirmState
	toasts       *giode.ToasterElement

	composer *composer
	chat     *chatView

	expanded map[string]bool
	inputs   map[string]*input.Input
	scrolls  map[string]*scroll.Scroll
	sidebar  *sidebarView
	refresh  map[string]bool // providers whose model list is loading

	providerStatus map[string]string
	providerOK     map[string]bool
	hfResults      []local.HFModel
	hfFiles        map[string][]local.HFFile
	hfBusy         bool
	hfErr          string
	hfSearchRun    int // counts searches, to drop superseded answers
}

// draft holds the choices for a chat not started yet.
type draft struct {
	mode    store.Mode
	agentID string
	web     bool
	depth   store.ResearchDepth
	model   store.ModelRef
}

// runState tracks a conversation's running turn.
type runState struct {
	cancel    context.CancelFunc
	mu        sync.Mutex
	approvals map[string]chan bool
}
