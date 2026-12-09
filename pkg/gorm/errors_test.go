package gorm

import (
	"errors"
	"testing"

	"gorm.io/gorm"
)

func TestIsDuplicateKey(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "gorm translated", err: gorm.ErrDuplicatedKey, want: true},
		{name: "mysql", err: errors.New("Error 1062: Duplicate entry 'a' for key 'uk'"), want: true},
		{name: "postgres", err: errors.New("duplicate key value violates unique constraint \"uk\""), want: true},
		{name: "sqlite", err: errors.New("UNIQUE constraint failed: users.username"), want: true},
		{name: "other", err: errors.New("connection refused"), want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsDuplicateKey(tc.err); got != tc.want {
				t.Fatalf("IsDuplicateKey() = %v, want %v", got, tc.want)
			}
		})
	}
}
