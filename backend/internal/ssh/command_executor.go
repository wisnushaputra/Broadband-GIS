package ssh

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	// "time" // Removed if not needed
	"broadband-gis/internal/models"
)

// CommandResult holds the output of a single command execution for a PON port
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
		log.Printf("[Executor] Command failed on OLT %s, removing stale connection: %v", olt.Name, err)
		e.pool.Remove(olt.ID)
		return "", err
	}

	return output, nil
}

// ExecutePONCommands runs "show gpon onu state" for each PON port on an OLT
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
			break
		}
	}

	return results
}

// DiscoverPONPorts runs "show card" to auto-discover all GPON/EPON ports on the OLT
func (e *CommandExecutor) DiscoverPONPorts(olt *models.OLTDevice, password string) ([]string, error) {
	if olt.Vendor != "ZTE_C320" {
		return nil, nil
	}

	output, err := e.ExecuteOnOLT(olt, password, "show card")
	if err != nil {
		return nil, fmt.Errorf("failed to run show card: %w", err)
	}

	var discoveredPorts []string
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		fields := strings.Fields(line)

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

			if lowerKey == "name" || lowerKey == "description" {
				if name == "" || lowerKey == "name" {
					name = val
				}
			} else if lowerKey == "sn" || lowerKey == "serial number" || lowerKey == "serial_number" {
				sn = val
			}
		}
	}
	return name, sn, nil
}

// FetchONUSignals runs "show pon power attenuation gpon-onu_X/X/X:Y" to fetch Rx and Tx optical power
func (e *CommandExecutor) FetchONUSignals(olt *models.OLTDevice, password string, onuIndex string) (float64, float64, error) {
	command := fmt.Sprintf("show pon power attenuation gpon-onu_%s", onuIndex)
	output, err := e.ExecuteOnOLT(olt, password, command)
	if err != nil {
		return 0, 0, err
	}

	var rx, tx float64
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "up") && strings.Contains(line, "Tx:") {
			idx := strings.Index(line, "Tx:")
			if idx != -1 {
				fmt.Sscanf(line[idx+3:], "%f", &tx)
			}
		} else if strings.Contains(line, "down") && strings.Contains(line, "Rx:") {
			idx := strings.Index(line, "Rx:")
			if idx != -1 {
				fmt.Sscanf(line[idx+3:], "%f", &rx)
			}
		}
	}
	return rx, tx, nil
}
