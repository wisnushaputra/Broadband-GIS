package ssh_test

import (
	"testing"
	"broadband-gis/internal/ssh"
	"github.com/stretchr/testify/assert"
)

func TestSSHPool_GetOrConnect_Fails(t *testing.T) {
	pool := ssh.NewSSHPool()
	
	// Should fail because there is no SSH server on 127.0.0.1:9999
	client, err := pool.GetOrConnect(1, "127.0.0.1", 9999, "admin", "admin")
	
	assert.Error(t, err)
	assert.Nil(t, client)
	assert.Equal(t, 0, pool.ActiveCount())
}

func TestSSHPool_RemoveAndCloseAll(t *testing.T) {
	pool := ssh.NewSSHPool()
	
	// Since we can't easily connect to a real SSH server here, 
	// we just test the Remove and CloseAll logic with an empty pool.
	pool.Remove(1) // Should not panic
	
	assert.Equal(t, 0, pool.ActiveCount())
	
	pool.CloseAll() // Should not panic
	assert.Equal(t, 0, pool.ActiveCount())
}
