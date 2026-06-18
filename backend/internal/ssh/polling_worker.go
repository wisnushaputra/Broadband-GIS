package ssh

import (
	"fmt"
	"log"
	"time"

	"broadband-gis/internal/models"
	"broadband-gis/internal/repositories"
	"broadband-gis/internal/utils"
)

// PollResult contains the raw output from polling a single OLT
type PollResult struct {
	OLT     *models.OLTDevice
	Results []CommandResult
	Error   error
}

// PollingWorker is responsible for polling a single OLT device
type PollingWorker struct {
	executor *CommandExecutor
	oltRepo      repositories.OLTRepository
	ponRepo      repositories.PONRepository
	customerRepo repositories.CustomerRepository
}

// NewPollingWorker creates a new polling worker
func NewPollingWorker(executor *CommandExecutor, oltRepo repositories.OLTRepository, ponRepo repositories.PONRepository, customerRepo repositories.CustomerRepository) *PollingWorker {
	return &PollingWorker{
		executor:     executor,
		oltRepo:      oltRepo,
		ponRepo:      ponRepo,
		customerRepo: customerRepo,
	}
}

// PollOLT executes a complete polling cycle for a single OLT device:
//  1. Decrypt the OLT password
//  2. Get/create SSH connection via pool
//  3. Execute PON commands for each PON port
//  4. Return raw output (parsing is done in Phase 7)
func (w *PollingWorker) PollOLT(olt *models.OLTDevice) PollResult {
	result := PollResult{OLT: olt}

	// Step 1: Decrypt password
	password, err := utils.Decrypt(olt.PasswordEncrypted)
	if err != nil {
		result.Error = fmt.Errorf("failed to decrypt password for OLT %s: %w", olt.Name, err)
		log.Printf("[Worker] %v", result.Error)
		return result
	}

	// Step 2: Load OLT with PON ports
	oltWithPorts, err := w.oltRepo.FindByID(olt.ID)
	if err != nil {
		result.Error = fmt.Errorf("failed to load OLT %s: %w", olt.Name, err)
		log.Printf("[Worker] %v", result.Error)
		return result
	}

	// Step 3: Always try SSH connection to verify OLT reachability
	_, sshErr := w.executor.pool.GetOrConnect(olt.ID, olt.IPAddress, olt.Port, olt.Username, password)

	if sshErr != nil {
		// SSH connection failed — mark OLT as disconnected
		log.Printf("[Worker] OLT %s SSH connection failed: %v", olt.Name, sshErr)
		oltWithPorts.IsActive = false
		w.oltRepo.Update(oltWithPorts)
		result.Error = sshErr
		return result
	}

	// SSH connection successful — update connected status
	now := time.Now()
	oltWithPorts.IsActive = true
	oltWithPorts.LastConnectedAt = now
	w.oltRepo.Update(oltWithPorts)
	log.Printf("[Worker] OLT %s SSH connected successfully", olt.Name)

	// Step 4: Auto-discover PON ports
	discoveredPorts, err := w.executor.DiscoverPONPorts(oltWithPorts, password)
	if err == nil && len(discoveredPorts) > 0 {
		existingPorts := make(map[string]bool)
		for _, p := range oltWithPorts.PONPorts {
			existingPorts[p.PONName] = true
		}

		for _, dp := range discoveredPorts {
			if !existingPorts[dp] {
				log.Printf("[Worker] Auto-discovered new PON port: %s", dp)
				if port, err := w.ponRepo.FindOrCreate(oltWithPorts.ID, dp); err == nil {
					// We only append it if it's new to this specific loop's oltWithPorts memory state,
					// but it's easier to just rebuild it if it wasn't there
					oltWithPorts.PONPorts = append(oltWithPorts.PONPorts, *port)
				}
			}
		}
	}

	// Step 4.7: Auto-Sync ONU Name and SN from OLT for newly discovered ONUs
	if w.customerRepo != nil {
		needsSync, _ := w.customerRepo.GetCustomersNeedingSync(oltWithPorts.ID)
		for _, c := range needsSync {
			// Build ONU Index (e.g., 1/1/1:1)
			onuIndex := c.PONPort.PONName + ":" + c.ONUID
			name, sn, err := w.executor.FetchONUDetails(oltWithPorts, password, onuIndex)
			if err == nil && (name != "" || sn != "") {
				log.Printf("[Worker] Auto-synced Customer %s: Name=%s, SN=%s", onuIndex, name, sn)
				if name != "" {
					c.Name = name
				}
				if sn != "" {
					c.ONUSerialNumber = sn
				}
				w.customerRepo.Update(&c)
			}
		}
	}

	// Step 4.8: If no PON ports registered, skip command execution
	if len(oltWithPorts.PONPorts) == 0 {
		log.Printf("[Worker] OLT %s has no PON ports registered, skipping command execution", olt.Name)
		return result
	}

	// Step 5: Execute commands on each PON port
	log.Printf("[Worker] Polling OLT %s (%s) — %d PON ports", olt.Name, olt.IPAddress, len(oltWithPorts.PONPorts))

	result.Results = w.executor.ExecutePONCommands(oltWithPorts, password, oltWithPorts.PONPorts)

	// Step 6: Update OLT active status based on results
	hasSuccessfulPoll := false
	for _, r := range result.Results {
		if r.Error == nil {
			hasSuccessfulPoll = true
			break
		}
	}

	if !hasSuccessfulPoll && len(result.Results) > 0 {
		oltWithPorts.IsActive = false
		w.oltRepo.Update(oltWithPorts)
		log.Printf("[Worker] OLT %s marked as inactive due to polling failures", olt.Name)
	} else if hasSuccessfulPoll {
		oltWithPorts.IsActive = true
		w.oltRepo.Update(oltWithPorts)
	}

	return result
}

// FetchONUDetailsWrapper exposes executor.FetchONUDetails to scheduler
func (w *PollingWorker) FetchONUDetailsWrapper(olt *models.OLTDevice, password string, onuIndex string) (string, string, error) {
	return w.executor.FetchONUDetails(olt, password, onuIndex)
}

// FetchONUSignalsWrapper exposes executor.FetchONUSignals to scheduler
func (w *PollingWorker) FetchONUSignalsWrapper(olt *models.OLTDevice, password string, onuIndex string) (float64, float64, error) {
	return w.executor.FetchONUSignals(olt, password, onuIndex)
}

// GetPassword decrypts and returns OLT credentials password
func (w *PollingWorker) GetPassword(olt *models.OLTDevice) (string, error) {
	return utils.Decrypt(olt.PasswordEncrypted)
}
