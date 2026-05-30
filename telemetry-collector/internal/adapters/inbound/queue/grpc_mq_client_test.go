package queue

import (
	"context"
	"net"
	"testing"
	"time"

	mqv1 "github.com/cisco-interview/telemetry/proto/mq/v1"
	"telemetry-collector/internal/infrastructure/config"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

const bufSize = 1024 * 1024

type fakeMQServer struct {
	mqv1.UnimplementedMessageQueueServiceServer
}

func (fakeMQServer) JoinGroup(context.Context, *mqv1.JoinRequest) (*mqv1.JoinResponse, error) {
	return &mqv1.JoinResponse{GenerationId: "gen-1"}, nil
}

func (fakeMQServer) GetAssignment(context.Context, *mqv1.AssignRequest) (*mqv1.AssignResponse, error) {
	return &mqv1.AssignResponse{
		Assignments: []*mqv1.PartitionAssignment{
			{Partition: 0, StartOffset: 0},
		},
	}, nil
}

func (fakeMQServer) Fetch(context.Context, *mqv1.FetchRequest) (*mqv1.FetchResponse, error) {
	return &mqv1.FetchResponse{
		Messages: []*mqv1.Message{
			{
				Partition: 0,
				Offset:    0,
				Payload:   []byte(`{"metric_name":"gpu.temperature","gpu_id":"g1","device":"d1","uuid":"u1","model_name":"M1","host_name":"h1","value":1,"labels_raw":"{}","processed_at_unix_nano":1735689600000000000}`),
			},
		},
	}, nil
}

func (fakeMQServer) CommitOffset(context.Context, *mqv1.CommitRequest) (*mqv1.CommitResponse, error) {
	return &mqv1.CommitResponse{Ok: true}, nil
}

func (fakeMQServer) Heartbeat(context.Context, *mqv1.HeartbeatRequest) (*mqv1.HeartbeatResponse, error) {
	return &mqv1.HeartbeatResponse{}, nil
}

func (fakeMQServer) LeaveGroup(context.Context, *mqv1.LeaveRequest) (*mqv1.LeaveResponse, error) {
	return &mqv1.LeaveResponse{Ok: true}, nil
}

func startFakeMQGRPC(t *testing.T) (*bufconn.Listener, func()) {
	t.Helper()
	lis := bufconn.Listen(bufSize)
	srv := grpc.NewServer()
	mqv1.RegisterMessageQueueServiceServer(srv, fakeMQServer{})
	go func() {
		if err := srv.Serve(lis); err != nil {
			t.Logf("grpc serve: %v", err)
		}
	}()
	return lis, func() { srv.Stop() }
}

func dialBufconn(ctx context.Context, lis *bufconn.Listener) (*grpc.ClientConn, error) {
	return grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return lis.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
}

func TestGRPCMQClientPullAckClose(t *testing.T) {
	lis, stop := startFakeMQGRPC(t)
	defer stop()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := dialBufconn(ctx, lis)
	if err != nil {
		t.Fatal(err)
	}

	c := &grpcMQClient{
		conn:         conn,
		cli:          mqv1.NewMessageQueueServiceClient(conn),
		group:        "telemetry-collector",
		topic:        "telemetry",
		memberID:     "test-member",
		nextOffset:   make(map[int32]int64),
		inFlight:     make(map[int32]struct{}),
		stopHB:       make(chan struct{}),
	}
	if err := c.joinAssignLocked(ctx); err != nil {
		t.Fatal(err)
	}

	msgs, err := c.Pull(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 1 || len(msgs[0].Body()) == 0 {
		t.Fatalf("messages: %#v", msgs)
	}
	if err := msgs[0].Retry(ctx, time.Millisecond); err != nil {
		t.Fatal(err)
	}
	msgs, err = c.Pull(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 1 {
		t.Fatalf("second pull: %d messages", len(msgs))
	}
	if err := msgs[0].Ack(ctx); err != nil {
		t.Fatal(err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestNewGRPCMQClientValidation(t *testing.T) {
	_, err := NewGRPCMQClient(config.Config{})
	if err == nil {
		t.Fatal("expected error for empty config")
	}
}

func TestMqMemberIDUsesConfig(t *testing.T) {
	if got := mqMemberID(config.Config{MQMemberID: "fixed-id"}); got != "fixed-id" {
		t.Fatalf("got %q", got)
	}
}
