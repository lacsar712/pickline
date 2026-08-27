package clock

import (
	"time"

	"github.com/lacsar712/pickline/internal/model"
)

type AcidWindow struct {
	clk      Clock
	duration time.Duration
}

func NewAcidWindow(clk Clock, duration time.Duration) *AcidWindow {
	if duration <= 0 {
		duration = 2 * time.Minute
	}
	return &AcidWindow{clk: clk, duration: duration}
}

func (w *AcidWindow) Active(anchor time.Time) bool {
	return ProcessWindowOpen(w.clk, anchor, w.duration)
}

func (w *AcidWindow) Require(anchor time.Time) error {
	if ProcessWindowOpen(w.clk, anchor, w.duration) {
		return nil
	}
	if ProcessWindowClosed(w.clk, anchor, w.duration) {
		return model.ErrRinseHold
	}
	return model.ErrRinseHold
}
