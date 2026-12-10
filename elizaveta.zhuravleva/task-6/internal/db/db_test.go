package db

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestDBServiceNames(t *testing.T) {
	methods := []struct {
		name  string
		query string
		call  func(DBService) ([]string, error)
		want  []string
	}{
		{
			name:  "GetNames",
			query: "SELECT name FROM users",
			call:  DBService.GetNames,
			want:  []string{"Anna", "Anna", "Ivan"},
		},
		{
			name:  "GetUniqueNames",
			query: "SELECT DISTINCT name FROM users",
			call:  DBService.GetUniqueNames,
			want:  []string{"Anna", "Ivan"},
		},
	}

	for _, method := range methods {
		t.Run(method.name, func(t *testing.T) {
			names := sqlmock.NewRows([]string{"name"})
			for _, name := range method.want {
				names.AddRow(name)
			}

			queryErr := errors.New("query failed")
			rowErr := errors.New("reading next row failed")

			cases := []struct {
				name      string
				rows      *sqlmock.Rows
				queryErr  error
				want      []string
				errPrefix string
				wantErr   error
			}{
				{
					name: "success",
					rows: names,
					want: method.want,
				},
				{
					name: "empty_result",
					rows: sqlmock.NewRows([]string{"name"}),
				},
				{
					name:      "query_error",
					queryErr:  queryErr,
					errPrefix: "db query:",
					wantErr:   queryErr,
				},
				{
					name:      "scan_error",
					rows:      sqlmock.NewRows([]string{"name"}).AddRow(nil),
					errPrefix: "rows scanning:",
				},
				{
					name: "row_error",
					rows: sqlmock.NewRows([]string{"name"}).
						AddRow("Anna").
						AddRow("Ivan").
						RowError(1, rowErr),
					errPrefix: "rows error:",
					wantErr:   rowErr,
				},
			}

			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					mockDB, mock, err := sqlmock.New(
						sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
					)
					if err != nil {
						t.Fatal(err)
					}
					t.Cleanup(func() {
						_ = mockDB.Close()
					})

					query := mock.ExpectQuery(method.query)
					if tc.queryErr != nil {
						query.WillReturnError(tc.queryErr)
					} else {
						query.WillReturnRows(tc.rows).RowsWillBeClosed()
					}

					got, err := method.call(New(mockDB))

					if tc.errPrefix == "" {
						if err != nil {
							t.Errorf("unexpected error: %v", err)
						}
					} else if err == nil || !strings.HasPrefix(err.Error(), tc.errPrefix) {
						t.Errorf("error = %v, want prefix %q", err, tc.errPrefix)
					}

					if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
						t.Errorf("error = %v, want wrapped error %v", err, tc.wantErr)
					}
					if !reflect.DeepEqual(got, tc.want) {
						t.Errorf("result = %#v, want %#v", got, tc.want)
					}
					if err := mock.ExpectationsWereMet(); err != nil {
						t.Error(err)
					}
				})
			}
		})
	}
}
