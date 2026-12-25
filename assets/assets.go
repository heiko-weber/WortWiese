package assets

import (
	"embed"
	"fmt"
	"io"
	"io/fs"
)

//go:embed fonts/PlaywriteDEGrund-Regular.ttf fonts/OFL-Playwrite.txt fonts/README.md vocabulary/wortliste.csv licenses/*
var files embed.FS

func Font() ([]byte, error) {
	return files.ReadFile("fonts/PlaywriteDEGrund-Regular.ttf")
}

func Vocabulary() ([]byte, error) {
	return files.ReadFile("vocabulary/wortliste.csv")
}

func WriteLicenses(w io.Writer) error {
	entries, err := fs.ReadDir(files, "licenses")
	if err != nil {
		return err
	}
	names := []string{"fonts/README.md", "fonts/OFL-Playwrite.txt"}
	for _, entry := range entries {
		names = append(names, "licenses/"+entry.Name())
	}
	for _, name := range names {
		data, err := files.ReadFile(name)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "\n--- %s ---\n%s\n", name, data); err != nil {
			return err
		}
	}
	return nil
}
