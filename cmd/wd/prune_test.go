package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func setupImages(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, n := range names {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func listDir(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func TestPruneImages(t *testing.T) {
	dir := setupImages(t,
		"hud-251231-2355.jpg", // old, unused: deleted
		"hud-260101-0000.jpg", // old, still used by a Space: kept
		"hud-260101-0005.jpg", // old, unused: deleted
		"hud-260101-0010.jpg", // previous: kept
		"hud-260101-0015.jpg", // current: kept
		"holiday.jpg",         // not ours: kept
		"hud-notes.jpg",       // not ours: kept
	)
	store := filepath.Join(t.TempDir(), "Index.plist")
	if err := os.WriteFile(store, []byte("bplist00\x00file:///x/current/hud-260101-0000.jpg\x08\x00"), 0644); err != nil {
		t.Fatal(err)
	}

	n, err := pruneImages(dir, store)
	if err != nil || n != 2 {
		t.Fatalf("pruneImages = %d, %v; want 2, nil", n, err)
	}
	want := []string{"holiday.jpg", "hud-260101-0000.jpg", "hud-260101-0010.jpg", "hud-260101-0015.jpg", "hud-notes.jpg"}
	if got := listDir(t, dir); !reflect.DeepEqual(got, want) {
		t.Errorf("left %v, want %v", got, want)
	}
}

func TestPruneImagesUnreadableStore(t *testing.T) {
	dir := setupImages(t, "hud-260101-0000.jpg", "hud-260101-0005.jpg", "hud-260101-0010.jpg")
	if _, err := pruneImages(dir, filepath.Join(dir, "missing.plist")); err == nil {
		t.Error("want an error when the wallpaper store can't be read")
	}
	if got := listDir(t, dir); len(got) != 3 {
		t.Errorf("images were deleted without a readable store, left %v", got)
	}
}
