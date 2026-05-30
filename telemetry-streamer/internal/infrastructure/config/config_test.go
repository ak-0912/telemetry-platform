package config

import (
	"testing"
	"time"
)

func TestConfigValidate(t *testing.T) {
	t.Parallel()

	cfg := Config{
		CSVPath:            "data.csv",
		StreamInterval:     1,
		ProbeAddr:          ":9001",
		QueueServiceURL:    "http://127.0.0.1:8081",
		QueueHighWatermark: 0.8,
		QueueCriticalMark:  0.95,
		StreamWorkers:      1,
		ShardTotal:         1,
		ShardIndex:         0,
		MQTopic:            "gpu-telemetry",
		MQKeyStrategy:      "gpu_id",
		MQKeyStatic:        "",
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config, got: %v", err)
	}

	cfgGRPC := cfg
	cfgGRPC.QueueServiceURL = "grpc://queue.default.svc.cluster.local:8081"
	if err := cfgGRPC.Validate(); err != nil {
		t.Fatalf("expected valid grpc URL config, got: %v", err)
	}
}

func TestLoadUsesMQGRPCAddrWhenQueueBackendGRPC(t *testing.T) {
	t.Setenv("QUEUE_BACKEND", "grpc")
	t.Setenv("MQ_GRPC_ADDR", "telemetry-message-queue:50051")
	t.Setenv("QUEUE_SERVICE_URL", "http://should-be-overridden:1")

	cfg := Load()
	if want := "grpc://telemetry-message-queue:50051"; cfg.QueueServiceURL != want {
		t.Fatalf("QueueServiceURL got=%q want=%q", cfg.QueueServiceURL, want)
	}
}

func TestLoadMQGRPCAddrWithScheme(t *testing.T) {
	t.Setenv("QUEUE_BACKEND", "grpc")
	t.Setenv("MQ_GRPC_ADDR", "grpcs://mq.example.com:443")

	cfg := Load()
	if want := "grpcs://mq.example.com:443"; cfg.QueueServiceURL != want {
		t.Fatalf("QueueServiceURL got=%q want=%q", cfg.QueueServiceURL, want)
	}
}

func TestLoadShardDefaultsAndOverrides(t *testing.T) {
	cfg := Load()
	if cfg.ShardTotal != 1 || cfg.ShardIndex != 0 {
		t.Fatalf("default shard config got total=%d index=%d", cfg.ShardTotal, cfg.ShardIndex)
	}

	t.Setenv("SHARD_TOTAL", "4")
	t.Setenv("SHARD_INDEX", "2")
	cfg = Load()
	if cfg.ShardTotal != 4 || cfg.ShardIndex != 2 {
		t.Fatalf("override shard config got total=%d index=%d", cfg.ShardTotal, cfg.ShardIndex)
	}
}

func TestLoadValidated(t *testing.T) {
	t.Setenv("CSV_PATH", "metrics.csv")
	t.Setenv("PROBE_ADDR", ":8080")
	t.Setenv("QUEUE_SERVICE_URL", "http://127.0.0.1:8081")
	t.Setenv("STREAM_INTERVAL_MS", "50")
	t.Setenv("STREAM_WORKERS", "1")

	cfg, err := LoadValidated()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.CSVPath != "metrics.csv" {
		t.Fatalf("CSVPath: %q", cfg.CSVPath)
	}
}

func TestLoadNumericEnvHelpers(t *testing.T) {
	t.Setenv("QUEUE_HIGH_WATERMARK", "0.75")
	t.Setenv("STREAM_INTERVAL_MS", "100")
	cfg := Load()
	if cfg.QueueHighWatermark != 0.75 {
		t.Fatalf("QueueHighWatermark: %v", cfg.QueueHighWatermark)
	}
	if cfg.StreamInterval != 100*time.Millisecond {
		t.Fatalf("StreamInterval: %v", cfg.StreamInterval)
	}
}

func TestConfigValidateInvalid(t *testing.T) {
	t.Parallel()

	cases := []Config{
		{CSVPath: "", ProbeAddr: ":8080", QueueServiceURL: "http://127.0.0.1:8081", StreamInterval: 1, StreamWorkers: 1, ShardTotal: 1, ShardIndex: 0, QueueHighWatermark: 0.8, QueueCriticalMark: 0.95, MQTopic: "t", MQKeyStrategy: "gpu_id"},
		{CSVPath: "a.csv", ProbeAddr: ":8080", QueueServiceURL: "bad://", StreamInterval: 1, StreamWorkers: 1, ShardTotal: 1, ShardIndex: 0, QueueHighWatermark: 0.8, QueueCriticalMark: 0.95, MQTopic: "t", MQKeyStrategy: "gpu_id"},
		{CSVPath: "a.csv", ProbeAddr: ":8080", QueueServiceURL: "http://127.0.0.1:8081", StreamInterval: 1, StreamWorkers: 0, ShardTotal: 1, ShardIndex: 0, QueueHighWatermark: 0.8, QueueCriticalMark: 0.95, MQTopic: "t", MQKeyStrategy: "gpu_id"},
		{CSVPath: "a.csv", ProbeAddr: ":8080", QueueServiceURL: "http://127.0.0.1:8081", StreamInterval: 1, StreamWorkers: 1, ShardTotal: 1, ShardIndex: 0, QueueHighWatermark: 0.95, QueueCriticalMark: 0.9, MQTopic: "t", MQKeyStrategy: "gpu_id"},
		{CSVPath: "a.csv", ProbeAddr: "", QueueServiceURL: "http://127.0.0.1:8081", StreamInterval: 1, StreamWorkers: 1, ShardTotal: 1, ShardIndex: 0, QueueHighWatermark: 0.8, QueueCriticalMark: 0.95, MQTopic: "t", MQKeyStrategy: "gpu_id"},
		{CSVPath: "a.csv", ProbeAddr: ":8080", QueueServiceURL: "ftp://127.0.0.1:8081", StreamInterval: 1, StreamWorkers: 1, ShardTotal: 1, ShardIndex: 0, QueueHighWatermark: 0.8, QueueCriticalMark: 0.95, MQTopic: "t", MQKeyStrategy: "gpu_id"},
		{CSVPath: "a.csv", ProbeAddr: ":8080", QueueServiceURL: "http://127.0.0.1:8081", StreamInterval: 1, StreamWorkers: 1, ShardTotal: 1, ShardIndex: 0, QueueHighWatermark: 0.8, QueueCriticalMark: 0.95, MQTopic: "", MQKeyStrategy: "gpu_id"},
		{CSVPath: "a.csv", ProbeAddr: ":8080", QueueServiceURL: "http://127.0.0.1:8081", StreamInterval: 1, StreamWorkers: 1, ShardTotal: 1, ShardIndex: 0, QueueHighWatermark: 0.8, QueueCriticalMark: 0.95, MQTopic: "t", MQKeyStrategy: "invalid"},
		{CSVPath: "a.csv", ProbeAddr: ":8080", QueueServiceURL: "http://127.0.0.1:8081", StreamInterval: 1, StreamWorkers: 1, ShardTotal: 0, ShardIndex: 0, QueueHighWatermark: 0.8, QueueCriticalMark: 0.95, MQTopic: "t", MQKeyStrategy: "gpu_id"},
		{CSVPath: "a.csv", ProbeAddr: ":8080", QueueServiceURL: "http://127.0.0.1:8081", StreamInterval: 1, StreamWorkers: 1, ShardTotal: 2, ShardIndex: 2, QueueHighWatermark: 0.8, QueueCriticalMark: 0.95, MQTopic: "t", MQKeyStrategy: "gpu_id"},
	}
	for _, tc := range cases {
		if err := tc.Validate(); err == nil {
			t.Fatalf("expected config validation error for %+v", tc)
		}
	}
}
