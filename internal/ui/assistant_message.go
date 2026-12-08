package ui

import (
	"fmt"
	"strconv"

	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/mehran9675/pocket-agent/internal/ui/theme"
	"github.com/mehran9675/pocket-agent/internal/ui/widgets"
	"github.com/xmhrnx/giode/v2"
)

// assistantRows lays a reply out as rows for the message list: cards,
// each tool group, and long text and thinking in chunks, so only the
// parts on screen are laid out (see widgets.VirtualColumn).
func (a *App) assistantRows(c *store.Conversation, m *store.Message, last bool) []msgRow {
	running := a.isRunning(c)
	// state changes with anything that may change a non-text row.
	state := fmt.Sprint(m.Version, last, running, a.expandedSig(m), a.loadingLLM != "", a.textEnv())
	var rows []msgRow
	// Only the reply's own text can be selected; add wraps interface
	// rows (cards, statuses, the footer) to keep them out.
	addText := func(key, token string, build func() widgets.El) {
		rows = append(rows, msgRow{Key: m.ID + "/" + key, Token: token, Gap: 12, Build: build})
	}
	add := func(key, token string, build func() widgets.El) {
		addText(key, token, func() widgets.El { return widgets.Unselectable(build()) })
	}
	if m.Compacted {
		add("compacted", state, func() widgets.El {
			return widgets.Row(widgets.St{Gap: 6}, widgets.Icon("layers", 13, theme.T.Faint),
				widgets.Text(tr("Earlier messages were summarized to save context"), theme.SizeFootnote, theme.T.Faint))
		})
	}
	if m.Research != nil {
		add("research", state, func() widgets.El { return a.researchCard(m) })
	}
	if len(m.Plan) > 0 {
		add("plan", state, func() widgets.El { return a.planCard(m.Plan, m.Streaming) })
	}
	size := a.textSize()
	env := a.textEnv()
	// Files that text names are in the conversation's workspace.
	dir := ""
	if c.Mode == store.ModeAgent {
		dir = a.st.Workspace(c.ID)
	}
	// Group consecutive tool calls so a burst of searches reads as one
	// step.
	for i := 0; i < len(m.Blocks); i++ {
		b := m.Blocks[i]
		switch b.Kind {
		case store.BlockReasoning:
			a.reasoningRows(m, i, b.Text, m.Streaming && i == len(m.Blocks)-1, add, addText)
		case store.BlockText:
			// Images, video and audio on lines of their own show as
			// media.
			for _, part := range a.textParts(m.ID, i, b.Text) {
				key := part.key
				switch part.kind {
				case "":
					addText(key, part.token+env, func() widgets.El { return a.markdownIn(m.ID+"/"+key, part.text, size, dir) })
				case mediaImage:
					it := a.image(part.src, dir)
					add(key, part.src+it.state(&a.images), func() widgets.El { return a.chatImage(m.ID+"/"+key, part.src, part.alt, dir) })
				default:
					add(key, part.src, func() widgets.El { return a.mediaCard(m.ID+"/"+key, part.kind, part.src, part.alt, dir) })
				}
			}
		case store.BlockTool:
			start := i
			var group []*store.ToolRun
			for ; i < len(m.Blocks) && m.Blocks[i].Kind == store.BlockTool; i++ {
				group = append(group, m.Blocks[i].Tool)
			}
			i--
			add(fmt.Sprintf("tools%d", start), state, func() widgets.El { return a.toolGroup(c, m, group) })
		}
	}
	if m.Streaming && (len(m.Blocks) == 0 || m.Blocks[len(m.Blocks)-1].Kind == store.BlockTool) && m.Research == nil && !awaitingApproval(m) {
		label := tr("Thinking")
		if a.loadingLLM != "" {
			label = tr("Loading model into memory")
		}
		add("spinner", label, func() widgets.El {
			return widgets.Row(widgets.St{Gap: 10, Padding: giode.Inset{Top: 2}},
				giode.Spinner(widgets.St{Width: 16, Height: 16, Color: theme.T.Primary}),
				widgets.Text(label, theme.SizeCallout, theme.T.Muted))
		})
	}
	if files := m.Files(); len(files) > 0 && !m.Streaming {
		add("files", state, func() widgets.El { return a.filesCard(c, files) })
	}
	if srcs := m.Sources(); len(srcs) > 0 && !m.Streaming {
		add("sources", state, func() widgets.El { return a.sourcesRow(m.ID, srcs) })
	}
	if m.Error != "" {
		add("error", state, func() widgets.El { return a.replyError(c, m, last, running) })
	}
	if m.Stopped {
		add("stopped", state, func() widgets.El {
			return widgets.Row(widgets.St{Gap: 6}, widgets.Icon("square", 13, theme.T.Faint), widgets.Text(tr("Stopped"), theme.SizeFootnote, theme.T.Faint))
		})
	}
	if !m.Streaming {
		add("footer", state, func() widgets.El { return a.messageFooter(c, m, last) })
	}
	return rows
}

// replyError shows why reply m failed or paused, with Retry, or
// Continue and Wrap up, when it's the last message and nothing runs.
func (a *App) replyError(c *store.Conversation, m *store.Message, last, running bool) widgets.El {
	// A paused agent isn't a failure: it reads as a notice.
	icon, color, bg := "triangle-alert", theme.T.Danger, theme.T.DangerSoft
	if m.Paused {
		icon, color, bg = "info", theme.T.Primary, theme.T.PrimarySoft
	}
	return widgets.Row(widgets.St{
		Gap: 10, Padding: giode.UniformInset(12), BorderRadius: 12, Width: -1, Align: giode.AlignStart,
		Background: bg, BorderWidth: 1, BorderColor: theme.Tint(color, 0.3),
	},
		widgets.Icon(icon, 18, color),
		giode.Box(widgets.St{FlexGrow: 1}, widgets.Text(m.Error, theme.SizeCallout, theme.T.Text)),
		widgets.When(last && !running && m.Paused, func() widgets.El {
			return widgets.Col(widgets.St{Gap: 8},
				widgets.Button("continue/"+m.ID, tr("Continue"), "play", widgets.BtnPrimary, func() { a.send(tr("Continue where you left off."), nil) }),
				widgets.Button("wrapup/"+m.ID, tr("Wrap up"), "check", widgets.BtnSecondary, func() { a.wrapUp(c) }))
		}),
		widgets.When(last && !running && !m.Paused, func() widgets.El {
			return widgets.Button("retry/"+m.ID, tr("Retry"), "rotate-ccw", widgets.BtnSecondary, func() { a.regenerate(c) })
		}),
	)
}

// awaitingApproval reports whether a tool call in m waits for the user.
func awaitingApproval(m *store.Message) bool {
	for _, b := range m.Blocks {
		if b.Tool != nil && b.Tool.Status == store.ToolPending {
			return true
		}
	}
	return false
}

// textPart is a piece of a reply's text block: a chunk of Markdown or a
// media line, with its row key and, for text, its content token.
type textPart struct {
	mediaPart
	key, token string
}

// textPartsEntry caches one text block's parts; used marks it as shown
// this frame.
type textPartsEntry struct {
	text  string
	parts []textPart
	used  bool
}

// textParts splits text block i of message id into chunks and media.
// The split is kept while the text is unchanged, so only a block that
// is streaming is split and hashed again on each frame.
func (a *App) textParts(id string, i int, text string) []textPart {
	k := id + "/" + strconv.Itoa(i)
	e := a.textCache[k]
	if e == nil || e.text != text {
		e = &textPartsEntry{text: text}
		for j, chunk := range splitMarkdown(text, chunkSize) {
			for n, part := range splitMedia(chunk) {
				p := textPart{mediaPart: part, key: fmt.Sprintf("t%d/%d/%d", i, j, n)}
				if part.kind == "" {
					p.token = textToken(part.text)
				}
				e.parts = append(e.parts, p)
			}
		}
		if a.textCache == nil {
			a.textCache = map[string]*textPartsEntry{}
		}
		a.textCache[k] = e
	}
	e.used = true
	return e.parts
}

// pruneTextParts drops the cached text no row used since the last call.
func (a *App) pruneTextParts() {
	for k, e := range a.textCache {
		if !e.used {
			delete(a.textCache, k)
			continue
		}
		e.used = false
	}
}
