package fxmodule

import (
	"context"
	"testing"
	"time"

	"telemetry-collector/internal/adapters/inbound/queue"
	"telemetry-collector/internal/adapters/outbound/dlq"
	app "telemetry-collector/internal/application/telemetry"
	domain "telemetry-collector/internal/domain/telemetry"
	"telemetry-collector/internal/infrastructure/config"
	"telemetry-collector/internal/infrastructure/retry"

	"go.uber.org/fx"
)

type fakeLifecycle struct {
	hook fx.Hook
}

func (f *fakeLifecycle) Append(h fx.Hook) {
	f.hook = h
}

type fakeRepo struct{}

func (fakeRepo) Save(context.Context, domain.Telemetry) error { return nil }

func TestProvideWorkerPool(t *testing.T) {
	pool := provideWorkerPool(config.Config{WorkerCount: 1})
	if pool == nil {
		t.Fatal("expected worker pool")
	}
	pool.Close()
}

func TestProvideConsumer(t *testing.T) {
	cfg := config.Config{QueueBatchSize: 3, PollInterval: time.Second}
	c := provideConsumer(cfg, queue.NewMockClient(), nil, nil, nil, retry.NewPolicy())
	if c == nil {
		t.Fatal("expected consumer")
	}
}

func TestProvideQueueClientMock(t *testing.T) {
	c, err := provideQueueClient(config.Config{QueueBackend: "mock"})
	if err != nil {
		t.Fatal(err)
	}
	if c == nil {
		t.Fatal("expected client")
	}
}

func TestProvideQueueClientGRPCRequiresAddr(t *testing.T) {
	_, err := provideQueueClient(config.Config{QueueBackend: "grpc"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestProvideQueueClientHTTPFallbackMock(t *testing.T) {
	c, err := provideQueueClient(config.Config{QueueBackend: "http"})
	if err != nil {
		t.Fatal(err)
	}
	if c == nil {
		t.Fatal("expected mock client")
	}
}

func TestRegisterQueueClientClose(t *testing.T) {
	lc := &fakeLifecycle{}
	registerQueueClientClose(lc, &closeableMockClient{})
	if lc.hook.OnStop == nil {
		t.Fatal("expected OnStop hook")
	}
	if err := lc.hook.OnStop(context.Background()); err != nil {
		t.Fatal(err)
	}
}

type closeableMockClient struct {
	closed bool
}

func (c *closeableMockClient) Pull(context.Context, int) ([]queue.Message, error) { return nil, nil }
func (c *closeableMockClient) Close() error {
	c.closed = true
	return nil
}

func TestRunConsumerLifecycleHooks(t *testing.T) {
	cfg := config.Config{QueueBatchSize: 1, PollInterval: time.Millisecond}
	workers := provideWorkerPool(config.Config{WorkerCount: 1})

	useCase := app.NewProcessUseCase(fakeRepo{})
	processor := queue.NewProtoProcessor(useCase)
	consumer := provideConsumer(cfg, queue.NewMockClient(), processor, dlq.NewProducer(), workers, retry.NewPolicy())

	lc := &fakeLifecycle{}
	runConsumer(lc, consumer, workers)

	if lc.hook.OnStart == nil || lc.hook.OnStop == nil {
		t.Fatal("expected lifecycle hooks to be registered")
	}
	if err := lc.hook.OnStart(context.Background()); err != nil {
		t.Fatalf("expected OnStart success, got %v", err)
	}
	time.Sleep(5 * time.Millisecond)
	if err := lc.hook.OnStop(context.Background()); err != nil {
		t.Fatalf("expected OnStop success, got %v", err)
	}
}
