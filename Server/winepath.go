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
	drive := "drive_" + letter
	ref := filepath.ToSlash(refDir)
	idx := strings.Index(ref+"/", "/"+drive+"/")
	if idx < 0 {
		return ""
	}
	rest := strings.ReplaceAll(winPath[3:], `\`, "/")
	return filepath.FromSlash(ref[:idx+1+len(drive)] + "/" + rest)
}
