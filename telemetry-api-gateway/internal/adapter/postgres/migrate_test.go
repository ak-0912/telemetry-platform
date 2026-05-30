package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/pashagolub/pgxmock/v4"
)

func TestMigrateExecError(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer mock.Close()

	mock.ExpectExec("CREATE TABLE").WillReturnError(errors.New("ddl failed"))

	err = Migrate(context.Background(), mock)
	if err == nil {
		t.Fatal("expected error")
	}
}
