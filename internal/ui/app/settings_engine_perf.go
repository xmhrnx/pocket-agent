package app

import (
	"runtime"
	"slices"
	"strconv"

	"github.com/mehran9675/pocket-agent/internal/local"
)

var (
	kvTypes      = []local.KVCacheType{local.KVF16, local.KVBF16, local.KVQ8_0, local.KVQ5_0, local.KVQ4_0}
	kvLabels     = []string{"F16", "BF16", "Q8_0", "Q5_0", "Q4_0"}
	flashModes   = []local.FlashAttn{local.FlashAttnAuto, local.FlashAttnOn, local.FlashAttnOff}
	flashLabels  = []string{key("Auto"), key("On"), key("Off")}
	loadModes    = []local.LoadMode{local.LoadAuto, local.LoadMmap, local.LoadRead, local.LoadLock}
	loadLabels   = []string{key("Auto"), key("Memory-map"), key("Read into RAM"), key("Lock in RAM")}
	batchSizes   = []int{64, 128, 256, 512, 1024, 2048}
	batchLabels  = []string{"64", "128", "256", "512", "1024", "2048"}
	threadLabels = func() []string {
		l := []string{key("Auto")}
		for i := 1; i <= runtime.NumCPU(); i++ {
			l = append(l, strconv.Itoa(i))
		}
		return l
	}()
)

// indexOr is the index of v in list, or def.
func indexOr[T comparable](list []T, v T, def int) int {
	if i := slices.Index(list, v); i >= 0 {
		return i
	}
	return def
}

func ifInt(c bool, a, b int) int {
	if c {
		return a
	}
	return b
}
