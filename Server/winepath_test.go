package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWineToHostPath(t *testing.T) {
	cases := []struct {
		name, winPath, refDir, want string
	}{
		{
			name:    "proton drive_c",
			winPath: "C:/users/steamuser/Documents/My Games/FarmingSimulator2025/mods/FS25_Alpine/maps/overview.dds",
			refDir:  "/home/u/compatdata/2300320/pfx/drive_c/users/steamuser/Documents/My Games/FarmingSimulator2025/modSettings/FS25_FarmMonitor",
			want:    "/home/u/compatdata/2300320/pfx/drive_c/users/steamuser/Documents/My Games/FarmingSimulator2025/mods/FS25_Alpine/maps/overview.dds",
		},
		{
			name:    "backslashes and lowercase drive letter",
			winPath: `c:\games\map\overview.dds`,
			refDir:  "/pfx/drive_c/users/steamuser",
			want:    "/pfx/drive_c/games/map/overview.dds",
		},
		{
			name:    "other drive letter",
			winPath: "D:/maps/overview.dds",
			refDir:  "/pfx/drive_c/users",
			want:    "",
		},
		{
			name:    "not a windows path",
			winPath: "/home/u/maps/overview.dds",
			refDir:  "/pfx/drive_c/users",
			want:    "",
		},
		{
			name:    "no wine prefix in reference dir",
			winPath: "C:/maps/overview.dds",
			refDir:  "/home/u/FarmingSimulator2025/modSettings/FS25_FarmMonitor",
			want:    "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := wineToHostPath(tc.winPath, tc.refDir); got != tc.want {
				t.Errorf("wineToHostPath(%q, %q) = %q, want %q", tc.winPath, tc.refDir, got, tc.want)
			}
		})
	}
}

// Reproduces the Proton bug: mapMeta.json holds a Windows path, the server
// runs natively on Linux and must still find the overview image.
func TestRebuildResolvesProtonPath(t *testing.T) {
	root := t.TempDir()
	game := filepath.Join(root, "pfx", "drive_c", "users", "steamuser", "Documents", "My Games", "FarmingSimulator2025")
	dataDir := filepath.Join(game, "modSettings", "FS25_FarmMonitor")
	ddsDir := filepath.Join(game, "mods", "FS25_Test", "maps")
	for _, d := range []string{dataDir, ddsDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(ddsDir, "overview.dds"), minimalDXT1(), 0o644); err != nil {
		t.Fatal(err)
	}
	meta := `{"overviewDdsPath":"C:/users/steamuser/Documents/My Games/FarmingSimulator2025/mods/FS25_Test/maps/overview.dds"}`
	metaPath := filepath.Join(dataDir, "mapMeta.json")
	if err := os.WriteFile(metaPath, []byte(meta), 0o644); err != nil {
		t.Fatal(err)
	}

	c := newMapCache()
	c.rebuild(metaPath)
	if len(c.getPNG()) == 0 {
		t.Fatal("overview PNG not built from Proton Windows path")
	}
}

// minimalDXT1 returns a 4x4 DXT1 DDS file (header + one black block).
func minimalDXT1() []byte {
	b := make([]byte, 128+8)
	copy(b[0:4], "DDS ")
	le32 := func(off int, v uint32) {
		b[off], b[off+1], b[off+2], b[off+3] = byte(v), byte(v>>8), byte(v>>16), byte(v>>24)
	}
	le32(4, 124) // header size
	le32(12, 4)  // height
	le32(16, 4)  // width
	le32(76, 32) // pixel format size
	le32(80, 4)  // DDPF_FOURCC
	copy(b[84:88], "DXT1")
	return b
}
