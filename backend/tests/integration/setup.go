//go:build ignore
// +build ignore

package integration

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
)

// CleanDatabase deletes or truncates all table rows in the database to prevent test pollution.
func CleanDatabase(db *gorm.DB) error {
	if db == nil {
		return nil
	}

	// Detect database dialect
	dialName := db.Dialector.Name()

	// List of tables in dependency order for safe wiping
	tables := []string{
		"webhook_delivery_logs",
		"webhook_subscriptions",
		"audit_logs",
		"login_attempts",
		"sessions",
		"kyc_records",
		"beneficial_owners",
		"user_activities",
		"user_preferences",
		"disputes",
		"approvals",
		"transactions",
		"payments",
		"stakings",
		"listings",
		"assets",
		"users",
	}

	if dialName == "postgres" {
		// PostgreSQL: TRUNCATE CASCADE with restart identity for fast and clean wipe
		return db.Exec(`TRUNCATE TABLE
			"webhook_delivery_logs",
			"webhook_subscriptions",
			"audit_logs",
			"login_attempts",
			"sessions",
			"kyc_records",
			"beneficial_owners",
			"user_activities",
			"user_preferences",
			"disputes",
			"approvals",
			"transactions",
			"payments",
			"stakings",
			"listings",
			"assets",
			"users"
		RESTART IDENTITY CASCADE;`).Error
	}

	// SQLite / In-memory: disable foreign keys, delete all records, re-enable foreign keys
	if err := db.Exec("PRAGMA foreign_keys = OFF;").Error; err != nil {
		return err
	}
	defer db.Exec("PRAGMA foreign_keys = ON;")

	deleteStmts := []string{
		"DELETE FROM webhook_delivery_logs;",
		"DELETE FROM webhook_subscriptions;",
		"DELETE FROM audit_logs;",
		"DELETE FROM login_attempts;",
		"DELETE FROM sessions;",
		"DELETE FROM kyc_records;",
		"DELETE FROM beneficial_owners;",
		"DELETE FROM user_activities;",
		"DELETE FROM user_preferences;",
		"DELETE FROM disputes;",
		"DELETE FROM approvals;",
		"DELETE FROM transactions;",
		"DELETE FROM payments;",
		"DELETE FROM stakings;",
		"DELETE FROM listings;",
		"DELETE FROM assets;",
		"DELETE FROM users;",
	}
	for _, stmt := range deleteStmts {
		if err := db.Exec(stmt).Error; err != nil {
			// Table might not exist in auto-migrated schema, ignore if missing
			continue
		}
	}

	return nil
}

// ResetDatabase wipes the database and re-seeds it with baseline test fixtures.
func ResetDatabase(db *gorm.DB, setup *TestSetup) error {
	if err := CleanDatabase(db); err != nil {
		return fmt.Errorf("failed to clean database: %w", err)
	}

	if setup != nil {
		setup.TestUsers = []TestUser{}
		setup.seedTestData(nil)
	}

	return nil
}
