package appupdate

import (
	"fmt"
	"strconv"
	"strings"
)

func installedVersionParts(version, build string) ([4]uint64, error) {
	if build != "" {
		version += "." + build
	}
	parts, err := versionParts(version)
	if err != nil {
		return parts, fmt.Errorf("read installed version: %w", err)
	}
	return parts, nil
}

// The release workflow accepts major.minor.patch with an optional Android
// build number. Compare each part numerically, including an explicit rebuild.
func versionParts(version string) ([4]uint64, error) {
	var parts [4]uint64
	fields := strings.Split(version, ".")
	if len(fields) < 3 || len(fields) > len(parts) {
		return parts, fmt.Errorf("invalid version %q", version)
	}
	for i, field := range fields {
		n, err := strconv.ParseUint(field, 10, 64)
		if err != nil {
			return parts, fmt.Errorf("invalid version %q: %w", version, err)
		}
		parts[i] = n
	}
	return parts, nil
}
