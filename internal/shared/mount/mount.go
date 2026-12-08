package mount

import (
	"os"
	"slices"
	"strconv"
	"strings"
)

const mountTable = "/proc/self/mountinfo"

// The kernel only reports changes made on this machine. A folder that lives
// on another machine gets no events for files written there, so it has to be
// looked at again and again instead.
var fileSystemsWithoutEvents = []string{
	"nfs", "nfs4", "cifs", "smb3", "smbfs", "9p", "afs", "ceph", "lustre", "ncpfs", "virtiofs",
	"vboxsf", "drvfs",
}

type Kind struct {
	Place      Place
	FileSystem string
}

type Place int

const (
	Unknown Place = iota
	Local
	Network
)

func (k Kind) String() string {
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

func FileSystemInTable(table string, folder string) (string, bool) {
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

func KindOfFileSystem(fileSystem string) Kind {
	hasNoEvents := slices.Contains(fileSystemsWithoutEvents, fileSystem) ||
		fileSystem == "fuse" ||
		strings.HasPrefix(fileSystem, "fuse.")

	if hasNoEvents {
		return Kind{Place: Network, FileSystem: fileSystem}
	}

	return Kind{Place: Local, FileSystem: fileSystem}
}

func KindOfFolder(folder string) Kind {
	table, err := os.ReadFile(mountTable)
	if err != nil {
		return Kind{}
	}

	fileSystem, found := FileSystemInTable(string(table), folder)
	if !found {
		return Kind{}
	}

	return KindOfFileSystem(fileSystem)
}
