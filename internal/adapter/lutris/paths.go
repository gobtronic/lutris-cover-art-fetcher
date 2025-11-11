package lutris

import (
	"os"
	"path/filepath"
)

type paths struct {
	DBFilePath      string
	BannersDirPath  string
	CoverArtDirPath string
}

// BuildPaths returns discovered Lutris paths (database file and media directories)
// for the current user, based on the standard Lutris layout.
func BuildPaths() (*paths, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return &paths{}, err
	}
	lutrisDir := filepath.Join(homeDir, ".local", "share", "lutris")
	return &paths{
		DBFilePath:      filepath.Join(lutrisDir, "pga.db"),
		BannersDirPath:  filepath.Join(lutrisDir, "banners"),
		CoverArtDirPath: filepath.Join(lutrisDir, "coverart"),
	}, nil
}
