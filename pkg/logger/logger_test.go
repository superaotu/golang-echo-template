package logger

import "testing"

func TestSync_IgnoresTerminalSyncError(t *testing.T) {
	log := New(t.TempDir(), "error")
	if err := log.Sync(); err != nil {
		t.Fatal(err)
	}
}
