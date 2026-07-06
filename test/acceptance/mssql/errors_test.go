package acceptance_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/ninthclowd/unixodbc"
	_ "github.com/ninthclowd/unixodbc"
)

func TestErrors(t *testing.T) {

	tests := []struct {
		description   string
		sql           string
		wantErrorCode int
		wantState     string
		wantMessage   string
	}{
		{
			description:   "it should return an error for an invalid table",
			sql:           `SELECT COUNT(*) FROM foo`,
			wantErrorCode: 208,
			wantState:     "42S02",
			wantMessage:   "Invalid object name",
		},
	}

	for _, test := range tests {
		t.Run(test.description, func(t *testing.T) {

			_, conn, ctx, finish := newTestConnection(t)
			defer finish()

			_, err := conn.QueryContext(ctx, test.sql)
			if err == nil {
				t.Fatalf("expected an error from query, got none")
			}

			unixErr, ok := errors.AsType[unixodbc.Error](err)
			if !ok {
				t.Fatalf("error was not a unixodbc.Error")
			}

			if unixErr.ErrorCode() != test.wantErrorCode {
				t.Errorf("expected error code to be %d. Got %d", test.wantErrorCode, unixErr.ErrorCode())
			}
			if unixErr.State() != test.wantState {
				t.Errorf("expected error state to be %s. Got %s", test.wantState, unixErr.State())
			}
			if !strings.Contains(unixErr.Message(), test.wantMessage) {
				t.Errorf("expected error message to contain %s. Got %s", test.wantMessage, unixErr.Message())
			}

		})

	}

}
