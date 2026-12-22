package database

import (
	"time"

	"github.com/parkerwinner/kor-AssetForge/metrics"
	"gorm.io/gorm"
)

const metricsStartKey = "assetforge:metrics:start"

func beforeMetrics(db *gorm.DB) {
	db.InstanceSet(metricsStartKey, time.Now())
}

func afterMetrics(operation string) func(*gorm.DB) {
	return func(db *gorm.DB) {
		value, ok := db.InstanceGet(metricsStartKey)
		if !ok {
			return
		}
		start, ok := value.(time.Time)
		if !ok {
			return
		}
		table := "unknown"
		if db.Statement != nil && db.Statement.Table != "" {
			table = db.Statement.Table
		}
		metrics.RecordDBQuery(operation, table, time.Since(start), db.Error)
	}
}

// RegisterQueryMetrics installs GORM callbacks that record query duration and
// error counts for create, query, update, delete, row and raw operations.
// The function is safe to call more than once for the same connection.
func RegisterQueryMetrics(db *gorm.DB) error {
	if db == nil {
		return nil
	}

	cb := db.Callback()

	if err := cb.Create().Before("gorm:create").Register("assetforge_metrics:create_before", beforeMetrics); err != nil {
		return err
	}
	if err := cb.Create().After("gorm:create").Register("assetforge_metrics:create_after", afterMetrics("create")); err != nil {
		return err
	}
	if err := cb.Query().Before("gorm:query").Register("assetforge_metrics:query_before", beforeMetrics); err != nil {
		return err
	}
	if err := cb.Query().After("gorm:query").Register("assetforge_metrics:query_after", afterMetrics("query")); err != nil {
		return err
	}
	if err := cb.Update().Before("gorm:update").Register("assetforge_metrics:update_before", beforeMetrics); err != nil {
		return err
	}
	if err := cb.Update().After("gorm:update").Register("assetforge_metrics:update_after", afterMetrics("update")); err != nil {
		return err
	}
	if err := cb.Delete().Before("gorm:delete").Register("assetforge_metrics:delete_before", beforeMetrics); err != nil {
		return err
	}
	if err := cb.Delete().After("gorm:delete").Register("assetforge_metrics:delete_after", afterMetrics("delete")); err != nil {
		return err
	}
	if err := cb.Row().Before("gorm:row").Register("assetforge_metrics:row_before", beforeMetrics); err != nil {
		return err
	}
	if err := cb.Row().After("gorm:row").Register("assetforge_metrics:row_after", afterMetrics("row")); err != nil {
		return err
	}
	if err := cb.Raw().Before("gorm:raw").Register("assetforge_metrics:raw_before", beforeMetrics); err != nil {
		return err
	}
	if err := cb.Raw().After("gorm:raw").Register("assetforge_metrics:raw_after", afterMetrics("raw")); err != nil {
		return err
	}
	return nil
}
