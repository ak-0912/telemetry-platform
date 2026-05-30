package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/pashagolub/pgxmock/v4"
)

func TestMigrateAppliesSchema(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()

	mock.ExpectExec("CREATE TABLE").WillReturnResult(pgxmock.NewResult("CREATE", 0))

	if err := Migrate(context.Background(), mock); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestTelemetryRepositoryListDistinctGPUIDs(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()

	rows := pgxmock.NewRows([]string{"gpu_id"}).
		AddRow("gpu-a").
		AddRow("gpu-b")
	mock.ExpectQuery(`SELECT DISTINCT gpu_id`).
		WillReturnRows(rows)

	repo := NewTelemetryRepository(mock)
	ids, err := repo.ListDistinctGPUIDs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 || ids[0] != "gpu-a" || ids[1] != "gpu-b" {
		t.Fatalf("ids: %#v", ids)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestTelemetryRepositoryListByGPU(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()

	created := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	start := int64(100)
	end := int64(200)
	rows := pgxmock.NewRows([]string{
		"id", "metric_name", "gpu_id", "device", "uuid", "model_name", "host_name",
		"value", "labels_raw", "processed_at_unix_nano", "created_at",
	}).AddRow(
		int64(1), "gpu.temp", "gpu-1", "dev0", "uuid-1", "A100", "host-1",
		42.5, "{}", int64(150), created,
	)
	mock.ExpectQuery(`FROM telemetry`).
		WithArgs("gpu-1", &start, &end).
		WillReturnRows(rows)

	repo := NewTelemetryRepository(mock)
	out, err := repo.ListByGPU(context.Background(), "gpu-1", &start, &end)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 {
		t.Fatalf("rows: %d", len(out))
	}
	if out[0].GPUID != "gpu-1" || out[0].Value != 42.5 || out[0].ProcessedAtUnixNano != 150 {
		t.Fatalf("telemetry: %+v", out[0])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
