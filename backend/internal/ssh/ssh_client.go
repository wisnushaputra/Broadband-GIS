package ssh

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"time"

	gossh "golang.org/x/crypto/ssh"
)

const (
	DialTimeout    = 10 * time.Second
	SessionTimeout = 30 * time.Second
)

// SSHClient wraps an SSH connection to an OLT device
type SSHClient struct {
	Host     string
	Port     int
	Username string
	client   *gossh.Client
}

// NewSSHClient creates a new SSHClient instance (does not connect yet)
func NewSSHClient(host string, port int, username string) *SSHClient {
	return &SSHClient{
		Host:     host,
		Port:     port,
		Username: username,
	}
}

// Connect establishes an SSH connection to the OLT device
func (s *SSHClient) Connect(password string) error {
	config := &gossh.ClientConfig{
		User: s.Username,
		Auth: []gossh.AuthMethod{
			gossh.Password(password),
			gossh.KeyboardInteractive(func(user, instruction string, questions []string, echos []bool) (answers []string, err error) {
				answers = make([]string, len(questions))
				for i := range answers {
					answers[i] = password
				}
				return answers, nil
			}),
		},
		HostKeyCallback: gossh.InsecureIgnoreHostKey(), // OLT devices don't use standard host keys
		Timeout:         DialTimeout,
		Config: gossh.Config{
			Ciphers: []string{
				"aes128-gcm@openssh.com", "chacha20-poly1305@openssh.com",
				"aes128-ctr", "aes192-ctr", "aes256-ctr",
				"aes128-cbc", "3des-cbc", "aes192-cbc", "aes256-cbc", "blowfish-cbc",
			},
			KeyExchanges: []string{
				"curve25519-sha256@libssh.org",
				"ecdh-sha2-nistp256", "ecdh-sha2-nistp384", "ecdh-sha2-nistp521",
				"diffie-hellman-group14-sha256",
				"diffie-hellman-group-exchange-sha256",
				"diffie-hellman-group14-sha1",
				"diffie-hellman-group1-sha1",
			},
			MACs: []string{
				"hmac-sha2-256-etm@openssh.com", "hmac-sha2-256",
				"hmac-sha1", "hmac-sha1-96",
				"hmac-md5",
			},
		},
	}

	address := fmt.Sprintf("%s:%d", s.Host, s.Port)
	client, err := gossh.Dial("tcp", address, config)
	if err != nil {
		return fmt.Errorf("SSH dial failed to %s: %w", address, err)
	}

	s.client = client
	log.Printf("[SSH] Connected to %s@%s", s.Username, address)
	return nil
}

// Execute runs a command on the OLT and returns the output
func (s *SSHClient) Execute(command string) (string, error) {
	if s.client == nil {
		return "", fmt.Errorf("SSH client not connected")
	}

	session, err := s.client.NewSession()
	if err != nil {
		return "", fmt.Errorf("failed to create SSH session: %w", err)
	}
	defer session.Close()

	// Network devices often require a PTY to execute commands
	modes := gossh.TerminalModes{
		gossh.ECHO:          0,
		gossh.TTY_OP_ISPEED: 14400,
		gossh.TTY_OP_OSPEED: 14400,
	}
	if err := session.RequestPty("xterm", 80, 40, modes); err != nil {
		log.Printf("[SSH] Warning: could not request PTY: %v", err)
	}

	in, err := session.StdinPipe()
	if err != nil {
		return "", fmt.Errorf("failed to get stdin pipe: %w", err)
	}

	out, err := session.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("failed to get stdout pipe: %w", err)
	}

	if err := session.Shell(); err != nil {
		return "", fmt.Errorf("failed to start shell: %w", err)
	}

	// Disable pagination and send command
	fmt.Fprintf(in, "terminal length 0\n")
	time.Sleep(100 * time.Millisecond) // Give it time to process
	fmt.Fprintf(in, "%s\n", command)
	time.Sleep(200 * time.Millisecond)
	fmt.Fprintf(in, "exit\n")

	// Read all output
	done := make(chan struct{})
	var outBuf bytes.Buffer

	go func() {
		io.Copy(&outBuf, out)
		session.Wait()
		close(done)
	}()

	// Wait for command to finish or timeout
	select {
	case <-done:
		return strings.TrimSpace(outBuf.String()), nil
	case <-time.After(3 * time.Second): // Give it 3 seconds to print everything
		// We expect the shell to hang since 'exit' might not close the connection immediately
		session.Close() // Force io.Copy to finish
		<-done          // Wait for goroutine
		outputStr := strings.TrimSpace(outBuf.String())
		if len(outputStr) > 0 {
			// If we got output, treat it as success even if it timed out waiting for EOF
			return outputStr, nil
		}
		return "", fmt.Errorf("command timed out and no output received")
	}
}

// IsConnected checks if the SSH connection is still alive
func (s *SSHClient) IsConnected() bool {
	if s.client == nil {
		return false
	}

	// Send a keepalive-style request to test the connection
	// For OLTs (network devices), they might reject the request if wantReply=true,
	// so we set it to false. If the connection is broken, SendRequest will fail to write.
	_, _, err := s.client.SendRequest("keepalive@openssh.com", false, nil)
	if err != nil {
		return false
	}
	return true
}

// Close closes the SSH connection
func (s *SSHClient) Close() error {
	if s.client != nil {
		log.Printf("[SSH] Closing connection to %s:%d", s.Host, s.Port)
		err := s.client.Close()
		s.client = nil
		return err
	}
	return nil
}

// IsReachable performs a quick TCP check to see if the host is reachable on the SSH port
func (s *SSHClient) IsReachable() bool {
	address := fmt.Sprintf("%s:%d", s.Host, s.Port)
	conn, err := net.DialTimeout("tcp", address, 3*time.Second)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}
