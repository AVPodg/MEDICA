package visits

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestFollowupReports(t *testing.T) {
	db := newTestSchema(t)
	applyMigrations(t, db, "000001_*.up.sql")
	execSQL(t, db, `
        INSERT INTO specialty (name) VALUES ('Therapy');
        INSERT INTO doctor (specialty_id, license_number, full_name)
            VALUES (1, 'D1', 'Doctor One');
        INSERT INTO patient (medical_record_number, full_name, birth_date)
            VALUES ('P1', 'Patient One', '2000-01-01'),
                   ('P2', 'Patient Two', '2000-01-02'),
                   ('P3', 'Patient Three', '2000-01-03');
        -- Исторические визиты создаются до установки проверки заключений.
        INSERT INTO appointment (patient_id, doctor_id, scheduled_at, status)
            VALUES (1, 1, '2030-01-01 09:00+03', 'completed'),
                   (1, 1, '2030-01-02 09:00+03', 'completed'),
                   (2, 1, '2030-01-03 09:00+03', 'completed');
        INSERT INTO medical_conclusion (appointment_id, conclusion_text)
            VALUES (2, 'Conclusion One'), (3, 'Conclusion Two');
    `)
	for _, pattern := range []string{"000002_*.up.sql", "000006_*.up.sql"} {
		applyMigrations(t, db, pattern)
	}
	execSQL(t, db, `
        INSERT INTO appointment (patient_id, doctor_id, scheduled_at)
            VALUES (1, 1, '2030-01-16 09:00+03'),
                   (2, 1, '2030-01-17 09:00+03'),
                   (3, 1, '2030-01-18 09:00+03');
        UPDATE appointment SET status = 'cancelled' WHERE appointment_id = 4;
    `)
	readQuery := func(t *testing.T, filename string) string {
		t.Helper()
		content, err := os.ReadFile(filepath.Join("..", "..", "..", "db", "reports", filename))
		if err != nil {
			t.Fatal(err)
		}
		return string(content)
	}

	t.Run("patients_without_upcoming_appointments", func(t *testing.T) {
		rows, err := db.Query(readQuery(t, "patients_without_upcoming_appointments.sql"), "2030-01-15 12:00+03")
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		type patient struct {
			id           int
			number, name string
		}
		var got []patient
		for rows.Next() {
			var p patient
			if err := rows.Scan(&p.id, &p.number, &p.name); err != nil {
				t.Fatal(err)
			}
			got = append(got, p)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		// Два завершённых визита и будущая отмена дают одного пациента.
		want := []patient{{1, "P1", "Patient One"}}
		if !slices.Equal(got, want) {
			t.Fatalf("patients = %+v, want %+v", got, want)
		}
	})

	t.Run("completed_appointments_without_conclusion", func(t *testing.T) {
		rows, err := db.Query(readQuery(t, "completed_appointments_without_conclusion.sql"))
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		type visit struct {
			id, patientID, doctorID int
			start                   string
		}
		var got []visit
		for rows.Next() {
			var v visit
			var start time.Time
			if err := rows.Scan(&v.id, &v.patientID, &v.doctorID, &start); err != nil {
				t.Fatal(err)
			}
			v.start = start.UTC().Format(time.RFC3339)
			got = append(got, v)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		// Визиты с заключением, запланированные и отменённый исключаются.
		want := []visit{{1, 1, 1, "2030-01-01T06:00:00Z"}}
		if !slices.Equal(got, want) {
			t.Fatalf("appointments = %+v, want %+v", got, want)
		}
	})
}
