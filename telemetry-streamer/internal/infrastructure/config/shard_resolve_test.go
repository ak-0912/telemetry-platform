package config

import (
	"strconv"
	"testing"
	"time"
)

func TestStatefulSetPodOrdinalRegex(t *testing.T) {
	t.Parallel()

	cases := []struct {
		host    string
		wantIdx int
		wantOK  bool
	}{
		{"telemetry-platform-telemetry-streamer-0", 0, true},
		{"telemetry-platform-telemetry-streamer-9", 9, true},
		{"my-laptop", 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.host, func(t *testing.T) {
			m := statefulSetPodOrdinal.FindStringSubmatch(tc.host)
			if !tc.wantOK {
				if len(m) != 0 {
					t.Fatalf("unexpected match for %q", tc.host)
				}
				return
			}
			if len(m) != 2 {
				t.Fatalf("expected match for %q", tc.host)
			}
			idx, err := strconv.Atoi(m[1])
			if err != nil || idx != tc.wantIdx {
				t.Fatalf("host %q got idx=%d want %d", tc.host, idx, tc.wantIdx)
			}
		})
	}
}

func TestKubernetesHTTPClientRequiresClusterCA(t *testing.T) {
	t.Parallel()
	_, err := kubernetesHTTPClient()
	if err == nil {
		t.Fatal("expected error when service account CA is unavailable")
	}
}

func TestApplyShardResolutionRespectsExplicitShardIndex(t *testing.T) {
	cfg := Config{
		ShardTotal: 3,
		ShardIndex: 2,
	}
	t.Setenv("STATEFULSET_NAME", "telemetry-platform-telemetry-streamer")
	t.Setenv("SHARD_INDEX", "2")

	cfg.applyShardResolution()
	if cfg.ShardIndex != 2 {
		t.Fatalf("explicit SHARD_INDEX got=%d want=2", cfg.ShardIndex)
	}
}

func TestApplyShardResolutionKeepsEnvWhenDiscoveryOff(t *testing.T) {
	cfg := Config{
		CSVPath:            "a.csv",
		StreamInterval:     time.Millisecond,
		ProbeAddr:          ":9001",
		QueueServiceURL:    "http://127.0.0.1:8081",
		QueueHighWatermark: 0.8,
		QueueCriticalMark:  0.95,
		StreamWorkers:      1,
		ShardTotal:         3,
		ShardIndex:         2,
		MQTopic:            "t",
		MQKeyStrategy:      "gpu_id",
	}
	t.Setenv("SHARD_DISCOVER_TOTAL", "false")
	t.Setenv("SHARD_INDEX", "2")
	cfg.applyShardResolution()
	if cfg.ShardTotal != 3 || cfg.ShardIndex != 2 {
		t.Fatalf("got total=%d index=%d", cfg.ShardTotal, cfg.ShardIndex)
	}
}
