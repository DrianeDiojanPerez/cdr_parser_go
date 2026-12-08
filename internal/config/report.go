package config

type Report struct {
	// Where the skip report of a single parsed file goes. Empty puts it
	// next to the SQL file.
	File string
}
