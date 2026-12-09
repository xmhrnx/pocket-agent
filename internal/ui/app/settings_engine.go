package app

import (
	"fmt"
	"strings"

	"github.com/mehran9675/pocket-agent/internal/store"
)

// samplingSummary describes the sampling settings in a line.
func samplingSummary(ls *store.LocalSettings) string {
	g := ls.Sampling
	s := fmt.Sprintf(tr("Temperature %.2f"), ls.Temperature)
	switch {
	case g.Mirostat == 2:
		s += tr(" · Mirostat")
	case g.DRYMultiplier > 0:
		s += tr(" · DRY")
	}
	return s + " · " + trn("up to {n} tokens", ls.MaxTokens)
}

// perfSummary describes the load options in a line.
func perfSummary(ls *store.LocalSettings) string {
	lo := ls.Load
	k, v := kvLabels[indexOr(kvTypes, lo.CacheTypeK, 0)], kvLabels[indexOr(kvTypes, lo.CacheTypeV, 0)]
	s := tr("KV cache {type}", "type", k)
	if k != v {
		s += "/" + v
	}
	s += tr(" · flash attention {mode}", "mode", strings.ToLower(tr(flashLabels[indexOr(flashModes, lo.FlashAttn, 0)])))
	if ls.GPULayers == 0 {
		s += tr(" · CPU only")
	}
	return s
}

// contextOptions are the context windows offered, in tokens; -1 is the
// model's own maximum.
var contextOptions = []struct {
	tokens int
	label  string
}{
	{2048, "2K"},
	{4096, "4K"},
	{8192, "8K"},
	{16384, "16K"},
	{32768, "32K"},
	{65536, "64K"},
	{131072, "128K"},
	{-1, key("Model max")},
}
