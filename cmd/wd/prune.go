package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
)

// keepNewest is how many images -no-archive always keeps: the current one, and the one
// before it in case macOS is still switching over.
const keepNewest = 2

// hudImageName matches the only files pruneImages may delete.
var hudImageName = regexp.MustCompile(`^hud-[0-9]{6}-[0-9]{4}\.jpg$`)

// wallpaperStorePath is where macOS records the wallpaper file of every Space.
func wallpaperStorePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library/Application Support/com.apple.wallpaper/Store/Index.plist"), nil
}

// pruneImages deletes the HUD images in dir except the newest keepNewest and any that
// storePath still mentions. Setting the wallpaper only changes the visible Space, so
// other Spaces keep pointing at older images and would go blank without them.
//
// The store is a binary plist with the file URLs embedded as plain ASCII, so a byte
// search finds them. If it can't be read, nothing is deleted.
func pruneImages(dir string, storePath string) (int, error) {
	store, err := os.ReadFile(storePath)
	if err != nil {
		return 0, fmt.Errorf("failed to read wallpaper store: %w", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, fmt.Errorf("failed to read image directory: %w", err)
	}

	var names []string
	for _, e := range entries {
		if e.Type().IsRegular() && hudImageName.MatchString(e.Name()) {
			names = append(names, e.Name())
		}
	}
	if len(names) <= keepNewest {
		return 0, nil
	}
	sort.Strings(names) // hud-YYMMDD-HHMM sorts by time

	deleted := 0
	for _, name := range names[:len(names)-keepNewest] {
		if bytes.Contains(store, []byte(name)) {
			continue
		}
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			log.Printf("Fetch: Warning: failed to delete old image: %v", err)
			continue
		}
		deleted++
	}
	return deleted, nil
}
