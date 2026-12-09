package local

// DefaultManifestURL lists the engine builds of the latest release.
const DefaultManifestURL = "https://github.com/xmhrnx/pocket-agent/releases/latest/download/engine-manifest.json"

// Manifest describes the published engine builds.
type Manifest struct {
	// Version identifies the build (llama.cpp commit and shim revision);
	// any change is an update.
	Version string `json:"version"`
	// ABI is the PA_ABI_VERSION the builds implement.
	ABI   int            `json:"abi"`
	Files []ManifestFile `json:"files"`
}

// ManifestFile is one platform's engine library.
type ManifestFile struct {
	OS      string `json:"os"`
	Arch    string `json:"arch"`
	Variant string `json:"variant,omitempty"`
	URL     string `json:"url"`
	SHA256  string `json:"sha256"`
	Size    int64  `json:"size"`
}
