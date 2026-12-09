package store

// Folder groups conversations in the sidebar.
type Folder struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Collapsed hides its conversations in the sidebar.
	Collapsed bool `json:"collapsed,omitempty"`
}

// Folder returns the folder with id, or nil.
func (s *Settings) Folder(id string) *Folder {
	for _, f := range s.Folders {
		if f.ID == id {
			return f
		}
	}
	return nil
}
