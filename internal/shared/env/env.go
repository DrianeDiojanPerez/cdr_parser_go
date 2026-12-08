package env

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type MissingError struct {
	Key string
}

func (e *MissingError) Error() string {
	return fmt.Sprintf("environment variable `%s` is required", e.Key)
}

type InvalidError struct {
	Key   string
	Value string
}

func (e *InvalidError) Error() string {
	return fmt.Sprintf("environment variable `%s` has an invalid value: %s", e.Key, e.Value)
}

// String gives the trimmed value. A blank value counts as not set, since
// Docker passes every setting, also the ones left empty.
func String(key string) (string, bool) {
	value := strings.TrimSpace(os.Getenv(key))

	return value, value != ""
}

func StringOr(key, fallback string) string {
	if value, ok := String(key); ok {
		return value
	}

	return fallback
}

func Required(key string) (string, error) {
	value, ok := String(key)
	if !ok {
		return "", &MissingError{Key: key}
	}

	return value, nil
}

func IntOr(key string, fallback, lowest, highest int) (int, error) {
	value, ok := String(key)
	if !ok {
		return fallback, nil
	}

	number, err := strconv.Atoi(value)
	if err != nil || number < lowest || number > highest {
		return 0, &InvalidError{Key: key, Value: value}
	}

	return number, nil
}

func List(key string) []string {
	value, _ := String(key)

	var entries []string

	for _, entry := range strings.Split(value, ",") {
		if entry = strings.TrimSpace(entry); entry != "" {
			entries = append(entries, entry)
		}
	}

	return entries
}
