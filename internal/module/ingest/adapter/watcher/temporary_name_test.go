package watcher

import "testing"

func TestTemporaryNamesAreToldApart(t *testing.T) {
	for _, name := range []string{".CS_1.dat.Xy7z", "CS_1.dat.part", "CS_1.DAT.TMP", "CS_1.dat.filepart", "a~"} {
		if !IsTemporaryName(name) {
			t.Errorf("%s must be temporary", name)
		}
	}

	for _, name := range []string{"CS_1.dat", "cdr.txt", "partial.dat", "tmp", "/in/.hidden/CS_1.dat"} {
		if IsTemporaryName(name) {
			t.Errorf("%s must not be temporary", name)
		}
	}
}
