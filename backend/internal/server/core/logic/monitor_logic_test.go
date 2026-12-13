package logic

import "testing"

func TestParseRedisInfo(t *testing.T) {
	info := parseRedisInfo("# Memory\r\nused_memory:1024\r\n# Stats\r\nkeyspace_hits:9\r\nkeyspace_misses:1\r\n")
	if info["used_memory"] != 1024 {
		t.Fatalf("used_memory = %d, want 1024", info["used_memory"])
	}
	if info["keyspace_hits"] != 9 || info["keyspace_misses"] != 1 {
		t.Fatalf("unexpected keyspace counters: %#v", info)
	}
}

func TestRate(t *testing.T) {
	if value := rate(160, 100, 2); value != 30 {
		t.Fatalf("rate = %v, want 30", value)
	}
	if value := rate(10, 20, 2); value != 0 {
		t.Fatalf("counter reset rate = %v, want 0", value)
	}
}

func TestAppendTrendKeepsLatestPoints(t *testing.T) {
	values := make([]int, 0, monitorTrendPoints+1)
	for index := 0; index <= monitorTrendPoints; index++ {
		values = appendTrend(values, index)
	}
	if len(values) != monitorTrendPoints {
		t.Fatalf("trend length = %d, want %d", len(values), monitorTrendPoints)
	}
	if values[0] != 1 || values[len(values)-1] != monitorTrendPoints {
		t.Fatalf("unexpected trend range: first=%d last=%d", values[0], values[len(values)-1])
	}
}
