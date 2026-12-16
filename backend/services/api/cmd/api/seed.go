package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"workscope/services/api/internal/auth"
	"workscope/services/api/internal/organisation"
	"workscope/services/api/internal/users"
)

// seed creates the demo organisation and seed users (Phase 1.4 — the full
// 250-employee synthetic dataset arrives with CSV import in Phase 2).
// Idempotent: safe to run repeatedly.
func seed(ctx context.Context, pool *pgxpool.Pool) error {
	orgStore := organisation.NewStore(pool)
	userStore := users.NewStore(pool)

	orgID, err := orgStore.Ensure(ctx, "Acme Technologies", "acme")
	if err != nil {
		return err
	}

	adminPassword := os.Getenv("SEED_ADMIN_PASSWORD")
	if adminPassword == "" {
		adminPassword = "workscope-dev" // demo only — override in any shared env
	}

	type seedUser struct {
		email, name, password string
		roles                 []string
	}
	for _, su := range []seedUser{
		{"admin@acme.test", "Admin User", adminPassword, []string{"administrator"}},
		{"viewer@acme.test", "Vera Viewer", adminPassword, []string{"viewer"}},
	} {
		if _, _, err := userStore.ByEmail(ctx, "acme", su.email); err == nil {
			log.Printf("seed: %s exists, skipping", su.email)
			continue
		}
		hash, err := auth.HashPassword(su.password)
		if err != nil {
			return err
		}
		u, err := userStore.Create(ctx, orgID, su.email, hash, su.name)
		if err != nil {
			return err
		}
		for _, r := range su.roles {
			if err := userStore.AssignRole(ctx, u.ID, r); err != nil {
				return err
			}
		}
		log.Printf("seed: created %s (%v)", su.email, su.roles)
	}

	if err := seedStructure(ctx, pool, orgID); err != nil {
		return err
	}

	fmt.Println("seed complete — org: acme | admin@acme.test / viewer@acme.test")
	return nil
}

// seedStructure creates the demo org's departments and teams (spec §19:
// 8 departments, 20 teams). Idempotent via ON CONFLICT.
func seedStructure(ctx context.Context, pool *pgxpool.Pool, orgID string) error {
	departments := []string{
		"Engineering", "Product", "Design", "People Operations",
		"Finance", "IT Support", "Sales", "Data",
	}
	teams := []struct{ dept, name string }{
		{"Engineering", "Platform"}, {"Engineering", "Backend"},
		{"Engineering", "Frontend"}, {"Engineering", "DevOps"},
		{"Engineering", "QA"}, {"Product", "Product Management"},
		{"Product", "Research"}, {"Design", "Product Design"},
		{"Design", "Brand"}, {"People Operations", "Recruitment"},
		{"People Operations", "HR Ops"}, {"Finance", "Accounting"},
		{"Finance", "FP&A"}, {"IT Support", "Service Desk"},
		{"IT Support", "Infrastructure"}, {"Sales", "Enterprise"},
		{"Sales", "SMB"}, {"Data", "Analytics Engineering"},
		{"Data", "Data Science"}, {"Engineering", "Mobile"},
	}
	deptIDs := map[string]string{}

	for _, name := range departments {
		var id string
		err := pool.QueryRow(ctx, `
			INSERT INTO departments (organisation_id, name)
			VALUES ($1, $2)
			ON CONFLICT DO NOTHING
			RETURNING id`, orgID, name).Scan(&id)
		if err != nil {
			// row already exists — fetch it
			if err2 := pool.QueryRow(ctx,
				`SELECT id FROM departments WHERE organisation_id = $1 AND name = $2`,
				orgID, name).Scan(&id); err2 != nil {
				return fmt.Errorf("seed department %s: %w", name, err2)
			}
		}
		deptIDs[name] = id
	}

	for _, t := range teams {
		if _, err := pool.Exec(ctx, `
			INSERT INTO teams (organisation_id, department_id, name)
			VALUES ($1, $2, $3)
			ON CONFLICT DO NOTHING`, orgID, deptIDs[t.dept], t.name); err != nil {
			return fmt.Errorf("seed team %s/%s: %w", t.dept, t.name, err)
		}
	}

	log.Printf("seed: %d departments, %d teams", len(departments), len(teams))
	return nil
}
