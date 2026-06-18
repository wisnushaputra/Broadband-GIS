package parser

// ONUStatus represents a parsed ONU status from OLT output
type ONUStatus struct {
	PONName    string  `json:"pon"`
	ONUIndex   string  `json:"onu_index"` // e.g. "1/1/1:13"
	ONUID      string  `json:"onu_id"`    // e.g. "13"
	AdminState string  `json:"admin_state"`
	OMCCState  string  `json:"omcc_state"`
	PhaseState string  `json:"phase_state"` // raw value from OLT
	Status     string  `json:"status"`      // mapped value: ONLINE, LOS, DYING_GASP, OFFLINE
	RxPower    float64 `json:"rx_power"`
	TxPower    float64 `json:"tx_power"`
}

// StatusMapping maps raw ZTE phase states to normalized status values
var StatusMapping = map[string]string{
	"working":   "ONLINE",
	"operation": "ONLINE",
	"LOS":       "LOS",
	"los":       "LOS",
	"DyingGasp": "DYING_GASP",
	"dyinggasp": "DYING_GASP",
	"Dyinggasp": "DYING_GASP",
	"OffLine":   "OFFLINE",
	"offline":   "OFFLINE",
	"Offline":   "OFFLINE",
	"unknown":   "OFFLINE",
}

// MapStatus converts a raw OLT phase state to a normalized status string
func MapStatus(rawPhaseState string) string {
	if mapped, ok := StatusMapping[rawPhaseState]; ok {
		return mapped
	}
	// Default unknown states to OFFLINE
	return "OFFLINE"
}
