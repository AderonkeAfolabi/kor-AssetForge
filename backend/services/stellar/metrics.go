// Package stellar exposes metrics helpers for Stellar/Soroban operations (#479).
package stellar

import (
	"time"

	"github.com/parkerwinner/kor-AssetForge/metrics"
)

// RecordOperation records the duration and outcome of a Stellar operation.
func RecordOperation(operation string, duration time.Duration, err error) {
	metrics.RecordStellarOperation(operation, duration, err)
}

// Instrument runs fn and records its duration and error status under operation.
func Instrument(operation string, fn func() error) error {
	start := time.Now()
	err := fn()
	RecordOperation(operation, time.Since(start), err)
	return err
}
