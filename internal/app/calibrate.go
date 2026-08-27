package app

import (
	"context"
	"fmt"
	"time"

	"github.com/lacsar712/pickline/internal/model"
)

// CalibrateProbe allows acceptance tests to inject feed calibration faults.
var CalibrateProbe func(ctx context.Context) error

const feedTempLimitC = 55.0

func (a *App) CalibrateFeed(ctx context.Context, tower model.TowerID, holder string) error {
	if err := a.feedLeases.Require(tower, holder, 30*time.Second); err != nil {
		return err
	}
	// The lease guards the heating key for the duration of the probe
	// calibration. CalibrateFeed is short-lived: once the probe finishes
	// (success or abort) the key must be returned so the next shift can
	// re-acquire it for升温. Release on every return path, otherwise a
	// mid-calibration fault leaves the lease dangling until its TTL and the
	// heating button stays occupied ("租约未还 / 锁还挂着").
	defer a.feedLeases.ReleaseHolder(tower, holder)
	if CalibrateProbe != nil {
		if err := CalibrateProbe(ctx); err != nil {
			return fmt.Errorf("calibrate: %w", err)
		}
	}
	return nil
}
