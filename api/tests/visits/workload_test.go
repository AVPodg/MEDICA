package visits

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestWeeklyDoctorWorkload(t *testing.T) {
	database := newTestSchema(t)
	for _, pattern := range []string{"000001_*.up.sql", "000002_*.up.sql", "000006_*.up.sql"} {
		applyMigrations(t, database, pattern)
	}
	execSQL(t, database, `
        INSERT INTO specialty (name) VALUES ('Therapy'), ('Cardiology');
        INSERT INTO doctor (specialty_id, license_number, full_name) VALUES
            (1, 'D1', 'Doctor One'), (1, 'D2', 'Doctor Two'),
            (1, 'D3', 'Doctor Three'), (1, 'D4', 'Doctor Four'),
            (2, 'D5', 'Doctor Five');
        INSERT INTO patient (medical_record_number, full_name, birth_date)
            VALUES ('P1', 'Patient One', '2000-01-01');
        INSERT INTO appointment (patient_id, doctor_id, scheduled_at, duration_minutes) VALUES
            (1, 1, '2030-01-07 09:00+03', 30),
            (1, 1, '2030-01-07 10:00+03', 30),
            (1, 1, '2030-01-07 11:00+03', 20),
            (1, 2, '2030-01-07 12:00+03', 60),
            (1, 3, '2030-01-08 09:00+03', 30),
            (1, 4, '2030-01-08 10:00+03', 20),
            (1, 5, '2030-01-08 11:00+03', 120),
            (1, 3, '2030-01-13 22:30+00', 90);
        INSERT INTO medical_conclusion (appointment_id, conclusion_text)
            VALUES (1, 'Complete'), (2, 'Complete');
        UPDATE appointment SET status = 'completed' WHERE appointment_id IN (1, 2);
        UPDATE appointment SET status = 'cancelled' WHERE appointment_id IN (3, 6);
    `)
	applyMigrations(t, database, "000013_*.up.sql")

	type workload struct {
		week                        string
		doctorID                    int
		doctor                      string
		specialtyID                 int
		specialty                   string
		total, completed, cancelled int64
		cancellationRate            float64
		minutes, rank               int64
	}
	checkReport := func(t *testing.T, from, to string, want []workload) {
		t.Helper()
		rows := queryReport(t, database, "weekly_doctor_workload.sql", 1, from, to)
		defer rows.Close()
		var got []workload
		for rows.Next() {
			var workloadResult workload
			var week time.Time
			if err := rows.Scan(&week, &workloadResult.doctorID, &workloadResult.doctor, &workloadResult.specialtyID,
				&workloadResult.specialty, &workloadResult.total, &workloadResult.completed, &workloadResult.cancelled,
				&workloadResult.cancellationRate, &workloadResult.minutes, &workloadResult.rank); err != nil {
				t.Fatal(err)
			}
			workloadResult.week = week.Format("2006-01-02")
			got = append(got, workloadResult)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("workload = %+v, want %+v", got, want)
		}
	}
	initial := []workload{
		{"2030-01-07", 1, "Doctor One", 1, "Therapy", 3, 2, 1, 1.0 / 3.0, 60, 1},
		{"2030-01-07", 2, "Doctor Two", 1, "Therapy", 1, 0, 0, 0, 60, 1},
		{"2030-01-07", 3, "Doctor Three", 1, "Therapy", 1, 0, 0, 0, 30, 3},
		{"2030-01-07", 4, "Doctor Four", 1, "Therapy", 1, 0, 1, 1, 0, 4},
	}
	t.Run("weekly_totals_and_ranks", func(t *testing.T) {
		checkReport(t, "2030-01-07", "2030-01-14", initial)
		checkReport(t, "2030-01-14", "2030-01-21", []workload{
			{"2030-01-14", 3, "Doctor Three", 1, "Therapy", 1, 0, 0, 0, 90, 1},
		})
	})
	t.Run("refresh_updates_totals_and_ranks", func(t *testing.T) {
		execSQL(t, database, `INSERT INTO appointment (patient_id, doctor_id, scheduled_at, duration_minutes)
            VALUES (1, 3, '2030-01-08 14:00+03', 60)`)
		checkReport(t, "2030-01-07", "2030-01-14", initial)
		refresh, err := os.ReadFile(filepath.Join("..", "..", "..", "db", "reports", "refresh_weekly_doctor_workload.sql"))
		if err != nil {
			t.Fatal(err)
		}
		execSQL(t, database, string(refresh))
		checkReport(t, "2030-01-07", "2030-01-14", []workload{
			{"2030-01-07", 3, "Doctor Three", 1, "Therapy", 2, 0, 0, 0, 90, 1},
			{"2030-01-07", 1, "Doctor One", 1, "Therapy", 3, 2, 1, 1.0 / 3.0, 60, 2},
			{"2030-01-07", 2, "Doctor Two", 1, "Therapy", 1, 0, 0, 0, 60, 2},
			{"2030-01-07", 4, "Doctor Four", 1, "Therapy", 1, 0, 1, 1, 0, 4},
		})
	})
}
