package local

// installedEngine is <dir>/current.json.
type installedEngine struct {
	Version string `json:"version"`
	File    string `json:"file"`
	SHA256  string `json:"sha256"`
}
