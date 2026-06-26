package runtime

import (
	"testing"
	"time"
)

func TestMarkServerStartedAndUptime(t *testing.T) {
	t.Cleanup(func() {
		serverStartedAt = time.Time{}
	})

	MarkServerStarted()
	boot := ServerStartedAt()
	if boot.IsZero() {
		t.Fatal("ServerStartedAt should be set after MarkServerStarted")
	}

	serverStartedAt = boot.Add(-time.Second)
	if got := ServerUptime(); got < time.Second {
		t.Fatalf("ServerUptime() = %v, want at least 1s", got)
	}
}
