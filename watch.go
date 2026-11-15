package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const watchInterval = 300 * time.Millisecond

// records a "version" of every file under `dirs` (path -> modtime+size).
func snapshot(dirs []string) map[string]string {
	snap := map[string]string{}
	for _, dir := range dirs {
		filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if info, err := os.Stat(p); err == nil {
				snap[p] = info.ModTime().String() + "/" + strconv.FormatInt(info.Size(), 10)
			}
			return nil
		})
	}
	return snap
}

func sameSnapshot(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// polls `dirs` for changes and calls onChange (debounced) after any. Blocks forever.
func Watch(dirs []string, onChange func()) {
	last := snapshot(dirs)
	for {
		time.Sleep(watchInterval)
		cur := snapshot(dirs)
		if sameSnapshot(last, cur) {
			continue
		}
		// wait until things stop changing (editors write in bursts).
		for {
			time.Sleep(watchInterval)
			next := snapshot(dirs)
			if sameSnapshot(cur, next) {
				break
			}
			cur = next
		}
		last = cur
		onChange()
	}
}
