package labupgrade

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

var upgradeScript = filepath.Join("..", "..", "..", "migrations", "legacy", "upgrade.sql")

func TestUpgradePreservesHistory(t *testing.T) {
	lab := newLab(t)
	before := lab.history()
	lab.run("-f", upgradeScript)
	lab.run("-f", upgradeScript)
	lab.requireHistory(before)
	lab.requireValue("SELECT array_agg(version ORDER BY version) FROM schema_migrations", "{1,2}")
	lab.requireValue("SELECT count(*) FROM medical_conclusion", "0")
	lab.requireValue("SELECT count(*) FROM appointment WHERE status = 'completed'", "2")

	lab.requireFailure("appointment_doctor_no_overlap", "-c", insertVisit(1, 2, "10:05"))
	lab.requireFailure("appointment_patient_no_overlap", "-c", insertVisit(2, 1, "10:15"))
	lab.run("-c", insertVisit(1, 2, "10:50"))
}

func TestConflictsKeepTheOriginalSchema(t *testing.T) {
	lab := newLab(t)
	lab.run("-c", insertVisit(1, 2, "10:05"))
	lab.run("-c", insertVisit(2, 1, "10:15"))
	before := lab.history()
	const appointmentConstraints = "SELECT string_agg(pg_get_constraintdef(oid), ',' ORDER BY conname) FROM pg_constraint WHERE conrelid = 'appointment'::regclass"
	originalConstraints := lab.run("-c", appointmentConstraints)

	message := lab.requireFailure("1/5 (doctor)", "-f", upgradeScript)
	if !strings.Contains(message, "1/6 (patient)") {
		t.Fatalf("missing patient conflict in %s", message)
	}
	lab.requireHistory(before)
	lab.requireValue(appointmentConstraints, originalConstraints)
	lab.requireValue("SELECT to_regclass('medical_conclusion') IS NULL AND to_regclass('schema_migrations') IS NULL", "t")
}

func TestConstraintFailureRollsBackConclusionTableAndVersions(t *testing.T) {
	lab := newLab(t)
	lab.run("-c", "ALTER TABLE appointment RENAME CONSTRAINT appointment_doctor_time_uk TO original_doctor_time_uk")
	before := lab.history()
	lab.requireFailure("appointment_doctor_time_uk", "-f", upgradeScript)
	lab.requireValue("SELECT to_regclass('medical_conclusion') IS NULL AND to_regclass('schema_migrations') IS NULL", "t")
	lab.requireHistory(before)
}

func TestUpgradeKeepsDocumentedConclusions(t *testing.T) {
	lab := newSchema(t)
	initialMigration := filepath.Join("..", "..", "..", "migrations", "000001_init_schema.up.sql")
	lab.run("-f", initialMigration, "-f", filepath.Join("testdata", "history.sql"))
	lab.run("-c", `
		CREATE TABLE schema_migrations (version bigint PRIMARY KEY, filename text NOT NULL, applied_at timestamptz DEFAULT now());
		INSERT INTO schema_migrations (version, filename) VALUES (1, '000001_init_schema.up.sql');
		INSERT INTO medical_conclusion VALUES (1, 'Documented conclusion', '2025-01-10 10:30+03');`)
	before := lab.run("-c", "SELECT to_jsonb(c) FROM medical_conclusion c")
	lab.run("-f", upgradeScript)
	lab.requireValue("SELECT to_jsonb(c) FROM medical_conclusion c", before)
}

func insertVisit(doctor, patient int, start string) string {
	return fmt.Sprintf(`INSERT INTO appointment (doctor_id, patient_id, scheduled_at, duration_minutes, status)
		VALUES (%d, %d, '2025-01-10 %s+03', 10, 'scheduled')`, doctor, patient, start)
}
