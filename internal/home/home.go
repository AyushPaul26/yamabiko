// Package home is the folder where Yamabiko keeps its things: ~/.yamabiko, or YAMABIKO_HOME.
package home

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/Joaopedroaquino/yamabiko/internal/tape"
)

// Dir is the folder. It may not exist yet.
func Dir() (string, error) {
	if dir := os.Getenv("YAMABIKO_HOME"); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	return filepath.Join(home, ".yamabiko"), err
}

// Tapes is where the command listen writes, and where the app looks.
func Tapes() (string, error) {
	dir, err := Dir()
	return filepath.Join(dir, "tapes"), err
}

var odd = regexp.MustCompile(`[^\p{L}\p{N}._-]+`)

// Tape is a new place for a tape. In a list of names, they are in the order of time.
func Tape(name string, at time.Time) (string, error) {
	dir, err := Tapes()
	name = strings.Trim(odd.ReplaceAllString(name, "-"), "-.")
	return filepath.Join(dir, at.Format("2006-01-02T15-04-05.000")+"-"+name+".jsonl"), err
}

// Create makes a file that only its owner can read, because what is said can be private.
func Create(path string) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	return os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
}

// Record starts a tape in a file. Without a path, it goes where the app looks. Every entry is in the file
// as soon as it is said, and a full disk is not a reason to stop the two that talk.
func Record(path, name string) (*tape.Recorder, *os.File, error) {
	if path == "" {
		var err error
		if path, err = Tape(name, time.Now()); err != nil {
			return nil, nil, err
		}
	}
	file, err := Create(path)
	if err != nil {
		return nil, nil, err
	}
	var write func(tape.Entry) error
	record := tape.NewRecorder(name, func(e tape.Entry) { _ = write(e) })
	if write, err = tape.Append(file, record.Header()); err != nil {
		_ = file.Close()
		return nil, nil, err
	}
	return record, file, nil
}
