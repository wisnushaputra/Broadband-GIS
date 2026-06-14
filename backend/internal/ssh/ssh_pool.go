package ssh

import (
	"fmt"
	"log"
	"sync"
	"time"
)

// SSHPool manages a pool of SSH connections, one per OLT device
type SSHPool struct {
	mu          sync.RWMutex
	connections map[uint]*SSHClient // key: OLT ID
	maxRetries  int
}

// NewSSHPool creates a new connection pool
func NewSSHPool() *SSHPool {
	return &SSHPool{
		connections: make(map[uint]*SSHClient),
		maxRetries:  3,
	}
}

// GetOrConnect retrieves an existing connection or creates a new one
func (p *SSHPool) GetOrConnect(oltID uint, host string, port int, username, password string) (*SSHClient, error) {
	// Fast path: check if we already have a live connection
	p.mu.RLock()
	client, exists := p.connections[oltID]
	p.mu.RUnlock()

	if exists && client.IsConnected() {
		return client, nil
	}

	// Slow path: need to create or reconnect
	p.mu.Lock()
	defer p.mu.Unlock()

	// Double-check after acquiring write lock
	client, exists = p.connections[oltID]
	if exists && client.IsConnected() {
		return client, nil
	}

	// Close stale connection if it exists
	if exists {
		client.Close()
		delete(p.connections, oltID)
	}

	// Connect with retry logic
	newClient, err := p.connectWithRetry(host, port, username, password)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to OLT %d after retries: %w", oltID, err)
	}

	p.connections[oltID] = newClient
	return newClient, nil
}

// connectWithRetry attempts to connect with exponential backoff
func (p *SSHPool) connectWithRetry(host string, port int, username, password string) (*SSHClient, error) {
	var lastErr error
	backoff := 1 * time.Second

	for attempt := 1; attempt <= p.maxRetries; attempt++ {
		client := NewSSHClient(host, port, username)
		err := client.Connect(password)
		if err == nil {
			return client, nil
		}

		lastErr = err
		log.Printf("[SSH Pool] Connection attempt %d/%d failed for %s:%d: %v", attempt, p.maxRetries, host, port, err)

		if attempt < p.maxRetries {
			time.Sleep(backoff)
			backoff *= 2 // exponential backoff: 1s, 2s, 4s
		}
	}

	return nil, lastErr
}

// Remove closes and removes a connection from the pool
func (p *SSHPool) Remove(oltID uint) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if client, exists := p.connections[oltID]; exists {
		client.Close()
		delete(p.connections, oltID)
		log.Printf("[SSH Pool] Removed connection for OLT %d", oltID)
	}
}

// CloseAll closes all connections in the pool (used during shutdown)
func (p *SSHPool) CloseAll() {
	p.mu.Lock()
	defer p.mu.Unlock()

	for oltID, client := range p.connections {
		client.Close()
		delete(p.connections, oltID)
	}
	log.Println("[SSH Pool] All connections closed")
}

// ActiveCount returns the number of active connections in the pool
func (p *SSHPool) ActiveCount() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return len(p.connections)
}
