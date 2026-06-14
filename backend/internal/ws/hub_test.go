package ws_test

import (
	"testing"
	"time"

	"broadband-gis/internal/ws"

	"github.com/stretchr/testify/assert"
)

func TestHub_InitAndBroadcast(t *testing.T) {
	hub := ws.InitHub()
	assert.NotNil(t, hub)
	assert.Equal(t, hub, ws.GlobalHub)

	go hub.Run()

	// Give the hub a moment to start
	time.Sleep(10 * time.Millisecond)

	// Since there are no clients, broadcasting should just drop or ignore
	// It shouldn't block or panic
	assert.NotPanics(t, func() {
		ws.Broadcast("test.event", map[string]string{"msg": "hello"})
	})
	
	// Wait to ensure broadcast was processed
	time.Sleep(10 * time.Millisecond)
}
