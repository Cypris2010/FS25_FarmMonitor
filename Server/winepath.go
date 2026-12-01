package main

import (
	"path/filepath"
	"strings"
)

// wineToHostPath maps a Windows path written by the game running under
// Wine/Proton (e.g. "C:/users/steamuser/...") to the host path inside the
// Wine prefix. The prefix is located from refDir, a host directory known to
// live inside it (the data dir), by finding its "drive_<letter>" component.
// Returns "" when winPath is not a drive-letter path or refDir is not inside
// a matching Wine drive.
func wineToHostPath(winPath, refDir string) string {
	if len(winPath) < 3 || winPath[1] != ':' || (winPath[2] != '/' && winPath[2] != '\\') {
		return ""
	}
	letter := strings.ToLower(winPath[:1])
	if letter < "a" || letter > "z" {
		return ""
	}
	rest := strings.ReplaceAll(winPath[3:], `\`, "/")
	// A Wine prefix maps every drive through dosdevices/<letter>: (c: to
	// drive_c, and under Proton s: to the Steam root and z: to /).
	if prefix := winePrefix(refDir); prefix != "" {
		if target, err := filepath.EvalSymlinks(filepath.Join(prefix, "dosdevices", letter+":")); err == nil {
			return filepath.Join(target, filepath.FromSlash(rest))
		}
	}
	drive := "drive_" + letter
	ref := filepath.ToSlash(refDir)
	idx := strings.Index(ref+"/", "/"+drive+"/")
	if idx < 0 {
		return ""
	}
	return filepath.FromSlash(ref[:idx+1+len(drive)] + "/" + rest)
}

// winePrefix returns the Wine prefix that refDir lies in (the folder holding
// its drive_<letter> folders), or "".
func winePrefix(refDir string) string {
	ref := filepath.ToSlash(refDir)
	for _, part := range strings.Split(ref, "/") {
		if len(part) == 7 && strings.HasPrefix(part, "drive_") {
			i := strings.Index(ref+"/", "/"+part+"/")
			return filepath.FromSlash(ref[:i])
		}
	}
	return ""
}
