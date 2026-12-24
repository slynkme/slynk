package keyserver

import (
	"bytes"
	"os"
	"path/filepath"
	"time"
)

// The start record: one line for each start and each clean stop, kept in the
// state folder. A start without its shares loses every waiting link, and the
// system's own journal can't say when or why afterwards: this server keeps it
// in memory, so a restart empties it. These lines can: a start "WITHOUT
// shares" is dated, and a crash shows as one with no "stopped" line before
// it. They hold a time and one of the phrases below, nothing else: nothing
// about requests, links, or how many there were.

// What a line says.
const (
	StartedWith    = "started with its saved shares"
	StartedNoFile  = "started WITHOUT shares: no shutdown file (a crash, or the machine lost power)"
	StartedBadFile = "started WITHOUT shares: the shutdown file was incomplete"
	StoppedSaved   = "stopped, shares saved"
)

// HistoryLines is how many lines the record keeps: the newest.
const HistoryLines = 64

// Note adds a line to the record at path: the time (UTC), then what. Older
// lines beyond HistoryLines are dropped. It writes through a temporary file
// renamed into place, so a crash leaves the old record or the new one.
func Note(path string, now int64, what string) error {
	old, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	lines := bytes.Split(bytes.TrimRight(old, "\n"), []byte("\n"))
	if len(old) == 0 {
		lines = nil
	}
	if keep := HistoryLines - 1; len(lines) > keep {
		lines = lines[len(lines)-keep:]
	}
	var b bytes.Buffer
	for _, l := range lines {
		b.Write(l)
		b.WriteByte('\n')
	}
	b.WriteString(time.Unix(now, 0).UTC().Format(time.RFC3339))
	b.WriteByte(' ')
	b.WriteString(what)
	b.WriteByte('\n')

	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(b.Bytes())
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	return syncDir(filepath.Dir(path))
}
