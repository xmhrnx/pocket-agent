package agent

import (
	"fmt"
	"os"
	"strings"

	"github.com/mehran9675/pocket-agent/internal/llm"
	"github.com/mehran9675/pocket-agent/internal/store"
)

func userMessage(st *store.Store, m *store.Message, vision bool) llm.Message {
	msg := llm.Message{Role: llm.RoleUser}
	var docs strings.Builder
	for _, a := range m.Attachments {
		switch a.Kind {
		case "image":
			if !vision {
				if text, err := os.ReadFile(st.AttachmentTextPath(a.ID)); err == nil && len(text) > 0 {
					fmt.Fprintf(&docs, "<attachment name=%q kind=\"image\">\n[The model can't view images; this is the text recognized in it.]\n%s\n</attachment>\n", a.Name, text)
					continue
				}
				fmt.Fprintf(&docs, "[Image %q attached; the current model can't view images.]\n", a.Name)
				continue
			}
			data, err := os.ReadFile(st.AttachmentPath(a.ID))
			if err != nil {
				continue
			}
			msg.Parts = append(msg.Parts, llm.Part{Kind: llm.PartImage, MIME: a.MIME, Data: data})
		default:
			text, err := os.ReadFile(st.AttachmentTextPath(a.ID))
			if err != nil {
				continue
			}
			r := []rune(string(text))
			fmt.Fprintf(&docs, "<attachment name=%q", a.Name)
			if a.Pages > 0 {
				fmt.Fprintf(&docs, " pages=\"%d\"", a.Pages)
			}
			docs.WriteString(">\n")
			if len(r) > inlineChars {
				docs.WriteString(string(r[:inlineChars]))
				fmt.Fprintf(&docs, "\n[... %d more characters - use read_attachment with name=%q and offset=%d to read on]", len(r)-inlineChars, a.Name, inlineChars)
			} else {
				docs.WriteString(string(r))
			}
			docs.WriteString("\n</attachment>\n\n")
		}
	}
	text := m.Text
	if docs.Len() > 0 {
		text = docs.String() + text
	}
	if strings.TrimSpace(text) == "" && len(msg.Parts) > 0 {
		text = "(see the attached image)"
	}
	msg.Parts = append(msg.Parts, llm.TextPart(text))
	return msg
}
