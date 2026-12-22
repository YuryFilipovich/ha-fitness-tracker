package metrics

import (
	"bytes"
	"context"
	"errors"
	"log"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

type awayHA struct {
	*fakeHA
	away atomic.Bool
}

func (a *awayHA) Template(ctx context.Context, template string) (string, error) {
	if a.away.Load() {
		return "", errors.New("no answer")
	}
	return a.fakeHA.Template(ctx, template)
}

// Home Assistant can be away for hours, for example during an update.
func TestLogDoesNotRepeatEveryMinute(t *testing.T) {
	w := newWorld(t)
	w.now = at("2027-01-01 12:00")
	ha := &awayHA{fakeHA: w.ha}
	ha.away.Store(true)
	w.s.src = ha
	var out bytes.Buffer
	defer log.SetOutput(log.Writer())
	log.SetOutput(&out)
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		go w.s.Run(ctx)
		time.Sleep(10*time.Minute + time.Second)
		synctest.Wait()
		ha.away.Store(false)
		time.Sleep(10 * time.Minute)
		cancel()
		synctest.Wait()
	})
	if got := strings.Count(out.String(), "\n"); got != 2 || !strings.Contains(out.String(), "read again") {
		t.Errorf("the log has %d lines:\n%s", got, out.String())
	}
}
