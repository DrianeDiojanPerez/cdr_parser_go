package watcher

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

const mountTable = "/proc/self/mountinfo"

// The kernel only reports changes made on this machine. A folder that lives
// on another machine gets no events for files written there, so it has to be
// looked at again and again instead.
var fileSystemsWithoutEvents = []string{
	"nfs", "nfs4", "cifs", "smb3", "smbfs", "9p", "afs", "ceph", "lustre", "ncpfs", "virtiofs",
	"vboxsf", "drvfs",
}

type FolderKind struct {
	Place      Place
	FileSystem string
}

type Place int

const (
	Unknown Place = iota
	Local
	Network
)

func (k FolderKind) String() string {
	switch k.Place {
	case Local:
		return "local " + k.FileSystem
	case Network:
		return "network " + k.FileSystem
	default:
		return "unknown"
	}
}

func unescapeMountPath(text string) string {
	out := make([]byte, 0, len(text))

	for at := 0; at < len(text); {
		if text[at] == '\\' && at+4 <= len(text) {
			if value, err := strconv.ParseUint(text[at+1:at+4], 8, 8); err == nil {
				out = append(out, byte(value))
				at += 4

				continue
			}
		}

		out = append(out, text[at])
		at++
	}

	return string(out)
}

func isInside(folder, mountPoint string) bool {
	if mountPoint == "/" || folder == mountPoint {
		return true
	}

	return strings.HasPrefix(folder, mountPoint+"/")
}

func partsOf(path string) int {
	return len(strings.FieldsFunc(path, func(letter rune) bool { return letter == '/' }))
}

func FileSystemInMountTable(table string, folder string) (string, bool) {
	var (
		found      string
		foundParts = -1
	)

	for line := range strings.Lines(table) {
		before, after, isMount := strings.Cut(strings.TrimRight(line, "\n"), " - ")
		fields := strings.Split(before, " ")

		if !isMount || len(fields) < 5 {
			continue
		}

		mountPoint := unescapeMountPath(fields[4])
		fileSystem, _, _ := strings.Cut(after, " ")

		// A later mount on the same place hides the earlier one.
		if isInside(folder, mountPoint) && partsOf(mountPoint) >= foundParts {
			found, foundParts = fileSystem, partsOf(mountPoint)
		}
	}

	return found, foundParts >= 0
}

func KindOfFileSystem(fileSystem string) FolderKind {
	hasNoEvents := slices.Contains(fileSystemsWithoutEvents, fileSystem) ||
		fileSystem == "fuse" ||
		strings.HasPrefix(fileSystem, "fuse.")

	if hasNoEvents {
		return FolderKind{Place: Network, FileSystem: fileSystem}
	}

	return FolderKind{Place: Local, FileSystem: fileSystem}
}

func KindOfFolder(folder string) FolderKind {
	table, err := os.ReadFile(mountTable)
	if err != nil {
		return FolderKind{}
	}

	fileSystem, found := FileSystemInMountTable(string(table), folder)
	if !found {
		return FolderKind{}
	}

	return KindOfFileSystem(fileSystem)
}

type Timing struct {
	Quiet     time.Duration
	PollEvery time.Duration
	// How long a file may stay open with no change before it is taken
	// without waiting for its writer to close it.
	CloseLimit time.Duration
}

func TimingFor(kind FolderKind, quiet time.Duration) Timing {
	if kind.Place == Local {
		return Timing{Quiet: quiet, PollEvery: quiet, CloseLimit: quiet * 30}
	}

	return Timing{Quiet: quiet * 6, PollEvery: quiet, CloseLimit: quiet * 6}
}
