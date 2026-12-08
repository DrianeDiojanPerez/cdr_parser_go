package files

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const fileMode = 0o644

func Exists(path string) bool {
	_, err := os.Lstat(path)

	return err == nil
}

// FreeName gives name back when the folder has no such file yet, and
// else name.2, name.3 and so on.
func FreeName(folder, name string) string {
	candidate := name

	for round := 2; Exists(filepath.Join(folder, candidate)); round++ {
		candidate = fmt.Sprintf("%s.%d", name, round)
	}

	return candidate
}

func Copy(from, to string) error {
	source, err := os.Open(from)
	if err != nil {
		return err
	}

	defer source.Close()

	target, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, fileMode)
	if err != nil {
		return err
	}

	if _, err := io.Copy(target, source); err != nil {
		target.Close()

		return err
	}

	return target.Close()
}

// The folders can be separate mounts, as they are in a container, and a
// rename does not work from one mount to another.
func Move(from, to string) error {
	if os.Rename(from, to) == nil {
		return nil
	}

	if err := Copy(from, to); err != nil {
		return fmt.Errorf("cannot copy to %s: %w", to, err)
	}

	if err := os.Remove(from); err != nil {
		return fmt.Errorf("cannot remove %s: %w", from, err)
	}

	return nil
}
