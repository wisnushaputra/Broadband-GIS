package scheduler_test

import (
	"testing"
	"broadband-gis/internal/scheduler"
	"github.com/stretchr/testify/assert"
)

func TestPollingScheduler_New(t *testing.T) {
	s := scheduler.NewPollingScheduler(nil, nil, nil, nil, nil, nil, nil)
	assert.NotNil(t, s)
}
