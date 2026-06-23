package monitor

import "testing"

func TestParseIPNeighbors(t *testing.T) {
	input := `192.168.1.1 dev en0 lladdr aa:bb:cc:dd:ee:ff REACHABLE
192.168.1.12 dev en0 lladdr 11:22:33:44:55:66 STALE
192.168.1.20 dev wlan0 FAILED`

	got := parseIPNeighbors(input, "en0")
	if len(got) != 2 {
		t.Fatalf("expected 2 neighbors, got %d", len(got))
	}
	if got[0].IP != "192.168.1.1" || !got[0].Online {
		t.Fatalf("unexpected first neighbor: %#v", got[0])
	}
}

func TestParseARP(t *testing.T) {
	input := `router.local (192.168.1.1) at aa:bb:cc:dd:ee:ff on en0 ifscope [ethernet]
? (192.168.1.50) at 11:22:33:44:55:66 on en0 ifscope [ethernet]`

	got := parseARP(input, "en0")
	if len(got) != 2 {
		t.Fatalf("expected 2 neighbors, got %d", len(got))
	}
	if got[0].Hostname != "router.local" || got[1].MAC != "11:22:33:44:55:66" {
		t.Fatalf("unexpected parsed neighbors: %#v", got)
	}
}
