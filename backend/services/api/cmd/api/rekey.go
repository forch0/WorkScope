package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"workscope/internal/credentials"
)

// rekey rotates the credential-encryption key: decrypts every
// data_sources.credentials_enc blob with CREDENTIAL_ENCRYPTION_KEY_OLD and
// re-encrypts it with CREDENTIAL_ENCRYPTION_KEY, all inside one transaction
// so a failure leaves the old state intact. RUNBOOK.md documents the flow:
// set both env vars, run `api rekey`, unset the old key.
func rekey(ctx context.Context, pool *pgxpool.Pool, newKeyB64 string) error {
	oldKeyB64 := os.Getenv("CREDENTIAL_ENCRYPTION_KEY_OLD")
	if oldKeyB64 == "" {
		return fmt.Errorf("CREDENTIAL_ENCRYPTION_KEY_OLD is required for rekey")
	}
	if oldKeyB64 == newKeyB64 {
		return fmt.Errorf("old and new keys are identical — nothing to rotate")
	}
	oldAEAD, err := credentials.New(oldKeyB64)
	if err != nil {
		return fmt.Errorf("old key: %w", err)
	}
	newAEAD, err := credentials.New(newKeyB64)
	if err != nil {
		return fmt.Errorf("new key: %w", err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := tx.Query(ctx,
		`SELECT id, credentials_enc FROM data_sources WHERE credentials_enc IS NOT NULL`)
	if err != nil {
		return err
	}
	type row struct {
		id   string
		blob []byte
	}
	var targets []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.blob); err != nil {
			rows.Close()
			return err
		}
		targets = append(targets, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, r := range targets {
		plain, err := credentials.Decrypt(oldAEAD, r.blob)
		if err != nil {
			return fmt.Errorf("decrypt %s with old key: %w", r.id, err)
		}
		blob, err := credentials.Encrypt(newAEAD, plain)
		if err != nil {
			return fmt.Errorf("encrypt %s with new key: %w", r.id, err)
		}
		if _, err := tx.Exec(ctx,
			`UPDATE data_sources SET credentials_enc = $1, updated_at = now() WHERE id = $2`,
			blob, r.id); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	fmt.Printf("rekey complete: %d credential blob(s) re-encrypted\n", len(targets))
	return nil
}
