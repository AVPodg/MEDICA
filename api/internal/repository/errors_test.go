package repository

import (
	"errors"
	"io"
	"testing"

	"github.com/lib/pq"

	"github.com/AVPodg/MEDICA/api/internal/model"
)

func TestDatabaseErrorPreservesUnavailableCauseAndDomainErrors(t *testing.T) {
	err := databaseError(io.EOF, false)
	if !errors.Is(err, model.ErrUnavailable) || !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
	if databaseError(err, false) != err {
		t.Fatal("unavailable error was wrapped twice")
	}
	if databaseError(nil, false) != nil {
		t.Fatal("nil error changed")
	}
	foreign := &pq.Error{Code: foreignKeyViolation}
	if !errors.Is(databaseError(foreign, true), model.ErrLinked) || !errors.Is(databaseError(foreign, false), model.ErrNotFound) {
		t.Fatal("foreign key mapping changed")
	}
	busy := &pq.Error{Code: exclusionViolation, Constraint: doctorOverlapConstraint}
	if !errors.Is(bookingError(busy), model.ErrDoctorBusy) {
		t.Fatal("booking conflict mapping changed")
	}
}
