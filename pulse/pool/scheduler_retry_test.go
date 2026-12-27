package pool

import (
	"bytes"
	"context"
	"errors"
	"log"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	cluelog "github.com/CaliLuke/loom/clue/log"
	"github.com/CaliLuke/loom/pulse/pulse"
)

type failingSchedule struct {
	*fakeSchedulerJobMap
	calls int
}

func (*failingSchedule) Name() string { return "queue" }

func (p *failingSchedule) Plan() (*JobPlan, error) {
	p.calls++
	if p.calls == 1 {
		return nil, errors.New("plan unavailable")
	}
	return nil, ErrScheduleStop
}

func (*failingSchedule) Reset(context.Context) error {
	return errors.New("reset unavailable")
}

func TestScheduleRetriesAfterPlanAndResetErrors(t *testing.T) {
	for _, adapter := range []string{"standard", "clue"} {
		t.Run(adapter, func(t *testing.T) {
			var out bytes.Buffer
			logger := pulse.StdLogger(log.New(&out, "", 0))
			if adapter == "clue" {
				logger = pulse.ClueLogger(cluelog.Context(t.Context(), cluelog.WithOutput(&out)))
			}
			producer := &failingSchedule{fakeSchedulerJobMap: newFakeSchedulerJobMap()}
			s := scheduler{name: producer.Name(), logger: logger, jobMap: producer, stop: make(chan struct{})}
			ticks := make(chan time.Time, 3)
			for range cap(ticks) {
				ticks <- time.Now()
			}
			close(ticks)
			s.scheduleJobs(t.Context(), &Ticker{C: ticks}, producer)
			require.Equal(t, 3, producer.calls)
			require.Contains(t, out.String(), "plan unavailable")
			require.Contains(t, out.String(), "reset unavailable")
			require.Contains(t, out.String(), producer.Name())
		})
	}
}
