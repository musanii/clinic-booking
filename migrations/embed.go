package migrations

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed 001_create_tables.sql
var schema string

// Setup creates the schema and inserts the assessment's initial data.
// It refuses to run if the doctors table already exists, preventing accidental
// duplicate or destructive setup on an initialized database.
func Setup(ctx context.Context, pool *pgxpool.Pool) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin setup transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var existing *string
	if err := tx.QueryRow(ctx, "SELECT to_regclass('public.doctors')::text").Scan(&existing); err != nil {
		return fmt.Errorf("check existing schema: %w", err)
	}
	if existing != nil {
		return fmt.Errorf("database is already initialized (public.doctors exists); refusing to run setup again")
	}

	if _, err := tx.Exec(ctx, schema, pgx.QueryExecModeSimpleProtocol); err != nil {
		return fmt.Errorf("apply schema: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO doctors (name, active)
		VALUES
			('Amina Hassan', TRUE),
			('Peter Mwangi', TRUE),
			('Grace Wanjiku', TRUE);

		INSERT INTO patients (name)
		VALUES ('Test Patient');

		INSERT INTO doctor_working_hours
			(doctor_id, day_of_week, start_time, end_time)
		SELECT
			doctors.id,
			days.day,
			periods.start_time,
			periods.end_time
		FROM doctors
		CROSS JOIN generate_series(1, 5) AS days(day)
		CROSS JOIN (
			VALUES
				(TIME '09:00', TIME '12:00'),
				(TIME '13:00', TIME '17:00')
		) AS periods(start_time, end_time);
	`, pgx.QueryExecModeSimpleProtocol)
	if err != nil {
		return fmt.Errorf("insert initial data: %w", err)
	}

	var doctorCount, patientCount, hoursCount int
	if err := tx.QueryRow(ctx, "SELECT COUNT(*) FROM doctors").Scan(&doctorCount); err != nil {
		return fmt.Errorf("verify doctors: %w", err)
	}
	if err := tx.QueryRow(ctx, "SELECT COUNT(*) FROM patients").Scan(&patientCount); err != nil {
		return fmt.Errorf("verify patients: %w", err)
	}
	if err := tx.QueryRow(ctx, "SELECT COUNT(*) FROM doctor_working_hours").Scan(&hoursCount); err != nil {
		return fmt.Errorf("verify working hours: %w", err)
	}
	if doctorCount != 3 || patientCount != 1 || hoursCount != 30 {
		return fmt.Errorf("seed verification failed: doctors=%d patients=%d working_hours=%d", doctorCount, patientCount, hoursCount)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit database setup: %w", err)
	}
	return nil
}
