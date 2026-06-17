package ssh

import (
	"fmt"
	"log"
	"strings"

	"broadband-gis/internal/models"
)

// CommandResult holds the output of a single command execution
type CommandResult struct {
	PONName string
	Output  string
	Error   error
}

// CommandExecutor executes SSH commands on OLT devices using the connection pool
type CommandExecutor struct {
	pool *SSHPool
}

// NewCommandExecutor creates a new command executor
func NewCommandExecutor(pool *SSHPool) *CommandExecutor {
	return &CommandExecutor{pool: pool}
}

// ExecuteOnOLT runs a single command on an OLT device
func (e *CommandExecutor) ExecuteOnOLT(olt *models.OLTDevice, password, command string) (string, error) {
	client, err := e.pool.GetOrConnect(olt.ID, olt.IPAddress, olt.Port, olt.Username, password)
	if err != nil {
		return "", fmt.Errorf("cannot connect to OLT %s: %w", olt.Name, err)
	}

	output, err := client.Execute(command)
	if err != nil {
		// Connection might be stale, remove it so next attempt reconnects
		log.Printf("[Executor] Command failed on OLT %s, removing stale connection: %v", olt.Name, err)
		e.pool.Remove(olt.ID)
		return "", err
	}

	return output, nil
}

// ExecutePONCommands runs "show gpon onu state" for each PON port on an OLT
// Returns a slice of CommandResult for each PON port
func (e *CommandExecutor) ExecutePONCommands(olt *models.OLTDevice, password string, ponPorts []models.PONPort) []CommandResult {
	results := make([]CommandResult, 0, len(ponPorts))

	for _, pon := range ponPorts {
		command := fmt.Sprintf("show gpon onu state gpon-olt_%s", pon.PONName)
		output, err := e.ExecuteOnOLT(olt, password, command)

		results = append(results, CommandResult{
			PONName: pon.PONName,
			Output:  output,
			Error:   err,
		})

		if err != nil {
			log.Printf("[Executor] Failed to poll PON %s on OLT %s: %v", pon.PONName, olt.Name, err)
			// If the connection itself is broken, stop polling this OLT
			break
		}
	}

	return results
}

// DiscoverPONPorts runs "show card" to auto-discover all GPON/EPON ports on the OLT
func (e *CommandExecutor) DiscoverPONPorts(olt *models.OLTDevice, password string) ([]string, error) {
	if olt.Vendor != "ZTE_C320" {
		return nil, nil // Only ZTE C320 supported for auto-discovery
	}

	output, err := e.ExecuteOnOLT(olt, password, "show card")
	if err != nil {
		return nil, fmt.Errorf("failed to run show card: %w", err)
	}
	
	log.Printf("[Executor] OLT %s show card output:\n%s", olt.Name, output)

	var discoveredPorts []string
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		fields := strings.Fields(line)

		// Expected format (at least 9 fields):
		// Rack Shelf Slot CfgType RealType Port HardVer SoftVer Status
		// 1    1     1    GTGO    GTGOG    8    V1.0.0  V2.1.0  INSERVICE
		if len(fields) >= 9 && fields[8] == "INSERVICE" {
			cfgType := fields[3]
			if strings.HasPrefix(cfgType, "GTG") || strings.HasPrefix(cfgType, "ETG") {
				shelf := fields[1]
				slot := fields[2]
				var portCount int
				fmt.Sscanf(fields[5], "%d", &portCount)

				for p := 1; p <= portCount; p++ {
					ponName := fmt.Sprintf("%s/%s/%d", shelf, slot, p)
					discoveredPorts = append(discoveredPorts, ponName)
				}
			}
		}
	}

	return discoveredPorts, nil
}

// FetchONUDetails runs "show gpon onu detail-info gpon-onu_X/X/X:Y" to fetch Name and SN
func (e *CommandExecutor) FetchONUDetails(olt *models.OLTDevice, password string, onuIndex string) (string, string, error) {
	command := fmt.Sprintf("show gpon onu detail-info gpon-onu_%s", onuIndex)
	output, err := e.ExecuteOnOLT(olt, password, command)
	if err != nil {
		return "", "", err
	}

	var name, sn string
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, ":") {
			parts := strings.SplitN(line, ":", 2)
			key := strings.TrimSpace(parts[0])
			val := strings.TrimSpace(parts[1])

			lowerKey := strings.ToLower(key)

			if key == "Name" || key == "Description" {
				if name == "" || key == "Name" {
					name = val
				}
			} else if lowerKey == "sn" || lowerKey == "serial number" || lowerKey == "serial_number" {
				sn = val
			}
		}
	}
	return name, sn, nil
}
