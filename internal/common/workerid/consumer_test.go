package workerid

import "testing"

func TestConsumerName(t *testing.T) {
	t.Setenv("POD_NAME", "")
	t.Setenv("WORKER_CONSUMER_ID", "")
	if got := ConsumerName("ai"); got != "ai-local" {
		t.Fatalf("got %q, want ai-local", got)
	}

	t.Setenv("WORKER_CONSUMER_ID", "node-a")
	if got := ConsumerName("ai"); got != "ai-node-a" {
		t.Fatalf("got %q, want ai-node-a", got)
	}

	t.Setenv("POD_NAME", "pod-7")
	if got := ConsumerName("workflow"); got != "workflow-pod-7" {
		t.Fatalf("got %q, want workflow-pod-7", got)
	}
}
