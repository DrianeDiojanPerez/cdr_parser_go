package watcher

import (
	"path/filepath"
	"strings"
)

var temporaryEndings = []string{".tmp", ".part", ".filepart", ".partial", "~"}

func IsTemporaryName(path string) bool {
	name := strings.ToLower(filepath.Base(path))

	if strings.HasPrefix(name, ".") {
		return true
	}

	for _, ending := range temporaryEndings {
		if strings.HasSuffix(name, ending) {
			return true
		}
	}

	return false
}
