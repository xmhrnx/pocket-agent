package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/xmhrnx/giode/v2/system/files"
	"github.com/xmhrnx/giode/v2/system/share"

	"github.com/mehran9675/pocket-agent/internal/llm"
	"github.com/mehran9675/pocket-agent/internal/store"
	"github.com/xmhrnx/giode/v2"
)

// conversationMarkdown exports c.
func conversationMarkdown(c *store.Conversation) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n_Exported from Pocket Agent on %s_\n\n", c.Title, time.Now().Format("2 Jan 2006 15:04"))
	for _, m := range c.Messages {
		switch m.Role {
		case llm.RoleUser:
			b.WriteString("## You\n\n" + m.Text + "\n\n")
			for _, at := range m.Attachments {
				fmt.Fprintf(&b, "_Attachment: %s_\n\n", at.Name)
			}
		case llm.RoleAssistant:
			b.WriteString("## Assistant")
			if m.Model != "" {
				b.WriteString(" (" + m.Model + ")")
			}
			b.WriteString("\n\n")
			for _, bl := range m.Blocks {
				switch bl.Kind {
				case store.BlockText:
					b.WriteString(bl.Text + "\n\n")
				case store.BlockTool:
					fmt.Fprintf(&b, "> 🔧 %s %s\n\n", bl.Tool.Name, bl.Tool.Args)
				case store.BlockReasoning:
					// The model's thinking isn't part of the transcript.
				}
			}
			if srcs := m.Sources(); len(srcs) > 0 {
				b.WriteString("**Sources**\n\n")
				for i, s := range srcs {
					fmt.Fprintf(&b, "%d. [%s](%s)\n", i+1, s.Title, s.URL)
				}
				b.WriteString("\n")
			}
		case llm.RoleSystem, llm.RoleTool:
			// Not shown in the conversation, so not exported.
		}
	}
	return b.String()
}

// exportConversation saves c as Markdown through the system picker.
func (a *App) exportConversation(c *store.Conversation) {
	a.saveMarkdown(safeFileName(c.Title)+".md", conversationMarkdown(c), tr("Conversation exported"))
}

// saveMarkdown saves text under name through the system picker and
// confirms with done.
func (a *App) saveMarkdown(name, text, done string) {
	go func() {
		w, err := files.Save(context.Background(), a.win, name)
		if errors.Is(err, giode.ErrCanceled) {
			return
		}
		if err == nil {
			_, err = io.WriteString(w, text)
			// Close commits the file on some platforms, so its error counts.
			if cerr := w.Close(); err == nil {
				err = cerr
			}
		}
		if err != nil {
			a.toast(giode.ToastError, tr("Export failed: {error}", "error", err))
			return
		}
		a.toast(giode.ToastSuccess, done)
	}()
}

func (a *App) shareText(text, subject string) {
	go func() {
		err := share.Share(context.Background(), a.win, share.Text{Text: text, Subject: subject})
		if errors.Is(err, giode.ErrNotSupported) {
			a.win.SetClipboard(text)
			a.toast(giode.ToastInfo, tr("Copied to the clipboard"))
		} else if err == nil && !isMobile() {
			a.toast(giode.ToastInfo, tr("Copied to the clipboard"))
		}
	}()
}

func (a *App) shareFile(path, mime string) {
	go func() {
		err := share.Share(context.Background(), a.win, share.File{Path: path, MIME: mime})
		if err != nil {
			a.toast(giode.ToastError, tr("Couldn't share: {error}", "error", err))
		}
	}()
}

// exportAll saves every conversation as one Markdown file.
func (a *App) exportAll() {
	var b strings.Builder
	for _, c := range a.convs {
		b.WriteString(conversationMarkdown(c))
		b.WriteString("\n---\n\n")
	}
	a.saveMarkdown("pocket-agent-export.md", b.String(), tr("Export saved"))
}
