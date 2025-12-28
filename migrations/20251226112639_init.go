package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(upInit, downInit)
}

func upInit(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS wallet (
		    wallet_id uuid PRIMARY KEY,
		    amount bigint NOT NULL,
		    operation_type text NOT NULL
		);`)
	if err != nil {
		return err
	}
	return nil
}

func downInit(ctx context.Context, tx *sql.Tx) error {
	// This code is executed when the migration is rolled back.

	_, err := tx.ExecContext(ctx, `DROP TABLE IF EXISTS wallet`)
	if err != nil {
		return err
	}
	return nil
}
