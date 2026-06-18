package scheduler

import (
	"fmt"
	"log"
	"sync"
	"time"

	"broadband-gis/internal/models"
	"broadband-gis/internal/parser"
	"broadband-gis/internal/repositories"
	"broadband-gis/internal/services"
	"broadband-gis/internal/ssh"
	"broadband-gis/internal/ws"
)

const (
	DefaultPollingInterval = 60 * time.Second
	DefaultWorkerCount     = 5
)

// PollingScheduler manages the polling loop and worker pool
type PollingScheduler struct {
	interval    time.Duration
	workerCount int
	worker      *ssh.PollingWorker
	parser      *parser.ZTEParser
	oltRepo     repositories.OLTRepository
	onuRepo     repositories.ONURealtimeRepository
	eventRepo    repositories.EventLogRepository
	ponRepo      repositories.PONRepository
	alertRepo    repositories.AlertRepository
	customerRepo repositories.CustomerRepository
	settings     services.SettingsService
	stopCh       chan struct{}
	running      bool
	mu           sync.Mutex
}

// NewPollingScheduler creates a new polling scheduler
func NewPollingScheduler(
	worker *ssh.PollingWorker,
	oltRepo repositories.OLTRepository,
	onuRepo repositories.ONURealtimeRepository,
	eventRepo repositories.EventLogRepository,
	ponRepo repositories.PONRepository,
	alertRepo repositories.AlertRepository,
	settings services.SettingsService,
	customerRepo repositories.CustomerRepository,
) *PollingScheduler {
	return &PollingScheduler{
		interval:     DefaultPollingInterval,
		workerCount:  DefaultWorkerCount,
		worker:       worker,
		parser:       parser.NewZTEParser(),
		oltRepo:      oltRepo,
		onuRepo:      onuRepo,
		eventRepo:    eventRepo,
		ponRepo:      ponRepo,
		alertRepo:    alertRepo,
		customerRepo: customerRepo,
		settings:     settings,
		stopCh:       make(chan struct{}),
	}
}

// SetInterval allows overriding the default polling interval
func (s *PollingScheduler) SetInterval(interval time.Duration) {
	s.interval = interval
}

// SetWorkerCount allows overriding the default worker count
func (s *PollingScheduler) SetWorkerCount(count int) {
	if count > 0 {
		s.workerCount = count
	}
}

// Start begins the polling loop in a background goroutine
func (s *PollingScheduler) Start() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		log.Println("[Scheduler] Already running")
		return
	}
	s.running = true
	s.mu.Unlock()

	log.Printf("[Scheduler] Starting with interval=%v, workers=%d", s.interval, s.workerCount)

	go func() {
		// Execute immediately on start
		s.executePollCycle()

		for {
			// Fetch dynamic interval from settings
			interval := s.interval
			if s.settings != nil {
				if conf, err := s.settings.GetSettings(); err == nil && conf.PollingInterval > 0 {
					interval = time.Duration(conf.PollingInterval) * time.Second
				}
			}

			select {
			case <-time.After(interval):
				s.executePollCycle()
			case <-s.stopCh:
				log.Println("[Scheduler] Stopped")
				return
			}
		}
	}()
}

// Stop halts the polling loop
func (s *PollingScheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return
	}
	s.running = false
	close(s.stopCh)
	log.Println("[Scheduler] Stop signal sent")
}

// executePollCycle runs one complete polling cycle across all active OLTs
func (s *PollingScheduler) executePollCycle() {
	startTime := time.Now()
	log.Println("[Scheduler] Poll cycle started")

	// Load active OLTs
	olts, err := s.oltRepo.FindAllActive()
	if err != nil {
		log.Printf("[Scheduler] Failed to load active OLTs: %v", err)
		return
	}

	if len(olts) == 0 {
		log.Println("[Scheduler] No active OLTs to poll")
		return
	}

	log.Printf("[Scheduler] Polling %d active OLTs with %d workers", len(olts), s.workerCount)

	// Create work channel and results channel
	oltCh := make(chan models.OLTDevice, len(olts))
	resultCh := make(chan ssh.PollResult, len(olts))

	// Start worker pool
	var wg sync.WaitGroup
	for i := 0; i < s.workerCount; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for olt := range oltCh {
				log.Printf("[Worker %d] Polling OLT: %s", workerID, olt.Name)
				result := s.worker.PollOLT(&olt)
				resultCh <- result
			}
		}(i)
	}

	// Send OLTs to workers
	for _, olt := range olts {
		oltCh <- olt
	}
	close(oltCh)

	// Wait for all workers to complete, then close results channel
	go func() {
		wg.Wait()
		close(resultCh)
	}()

	// Process results
	totalONUs := 0
	totalEvents := 0
	for result := range resultCh {
		if result.Error != nil {
			log.Printf("[Scheduler] OLT %s poll error: %v", result.OLT.Name, result.Error)

			// Mass update ONUs to OLT_DISCONNECT
			errEvent := s.eventRepo.LogMassOLTDisconnect(result.OLT.ID)
			if errEvent != nil {
				log.Printf("[Scheduler] Failed to log mass disconnect events for OLT %s: %v", result.OLT.Name, errEvent)
			}

			errUpdate := s.onuRepo.SetAllToOLTDisconnected(result.OLT.ID)
			if errUpdate != nil {
				log.Printf("[Scheduler] Failed to mass update ONUs to disconnect for OLT %s: %v", result.OLT.Name, errUpdate)
			} else {
				// Broadcast that things changed
				ws.Broadcast("customer.status.changed", nil)
			}

			continue
		}

		// Decrypt password once per successful OLT poll for FetchONUDetails fallback
		password, errPass := s.worker.GetPassword(result.OLT)
		if errPass != nil {
			log.Printf("[Scheduler] Warning: failed to decrypt password for details fallback for OLT %s: %v", result.OLT.Name, errPass)
		}

		// Parse raw outputs
		for _, cmdResult := range result.Results {
			if cmdResult.Error != nil {
				continue
			}

			onuStatuses := s.parser.Parse(cmdResult.PONName, cmdResult.Output)
			totalONUs += len(onuStatuses)

			offlineOrLosCount := 0

			// Update realtime table and generate events
			for _, onuStatus := range onuStatuses {
				if onuStatus.Status == "LOS" || onuStatus.Status == "OFFLINE" {
					offlineOrLosCount++
				}
				events := s.processONUStatus(result.OLT, onuStatus, password)
				totalEvents += events
			}

			// Evaluate Mass Outage for this PON
			s.evaluateMassOutage(result.OLT, cmdResult.PONName, offlineOrLosCount, len(onuStatuses))
		}
	}

	elapsed := time.Since(startTime)
	log.Printf("[Scheduler] Poll cycle completed in %v — %d ONUs processed, %d events generated", elapsed, totalONUs, totalEvents)
	
	// Broadcast general updates when poll cycle completes
	ws.Broadcast("dashboard.updated", map[string]interface{}{
		"total_onus":   totalONUs,
		"total_events": totalEvents,
		"elapsed_ms":   elapsed.Milliseconds(),
	})
	ws.Broadcast("pon.updated", nil)
	ws.Broadcast("olt.status.changed", nil)
}

// processONUStatus updates the realtime table and generates events if status changed
func (s *PollingScheduler) processONUStatus(olt *models.OLTDevice, onu parser.ONUStatus, password string) int {
	now := time.Now()
	eventsGenerated := 0

	// --- AUTO DISCOVERY ---
	// 1. Ensure PON Port exists
	pon, err := s.ponRepo.FindOrCreate(olt.ID, onu.PONName)
	if err != nil {
		log.Printf("[Scheduler] Auto-discovery: Failed to ensure PON port %s: %v", onu.PONName, err)
		return 0
	}

	// 2. Ensure Customer exists
	customer, err := s.customerRepo.FindOrCreateAutoDiscovered(olt.ID, pon.ID, onu.PONName, onu.ONUID)
	if err != nil {
		log.Printf("[Scheduler] Auto-discovery: Failed to ensure Customer %s: %v", onu.ONUIndex, err)
		return 0
	}

	customerKey := customer.CustomerID

	// Find existing realtime record
	existing, err := s.onuRepo.FindByCustomerID(customerKey)

	// Fetch signals fallback if ONLINE and we have password
	var rx, tx float64
	if onu.Status == "ONLINE" && password != "" {
		log.Printf("[Scheduler] Fetching signals for ONLINE ONU %s", onu.ONUIndex)
		_, _, fetchedRx, fetchedTx, errSig := s.worker.FetchONUDetails(olt, password, onu.ONUIndex)
		if errSig == nil {
			rx = fetchedRx
			tx = fetchedTx
			log.Printf("[Scheduler] Fetched signals for %s: Rx=%.2f, Tx=%.2f", onu.ONUIndex, rx, tx)
		} else {
			log.Printf("[Scheduler] Warning: failed to fetch signals for %s: %v", onu.ONUIndex, errSig)
		}
	} else {
		log.Printf("[Scheduler] Skipping signals for ONU %s: status=%s, hasPassword=%t", onu.ONUIndex, onu.Status, password != "")
	}

	if err != nil {
		// New ONU — create realtime record
		newRecord := &models.ONURealtime{
			CustomerID: customerKey,
			Status:     onu.Status,
			SignalRx:   rx,
			SignalTx:   tx,
			LastSeenAt: now,
			UpdatedAt:  now,
		}
		if err := s.onuRepo.Upsert(newRecord); err != nil {
			log.Printf("[Scheduler] Failed to create ONU realtime record for %s: %v", customerKey, err)
		}
		return 0
	}

	// Check for status change → generate event
	if existing.Status != onu.Status {
		event := &models.EventLog{
			CustomerID: customerKey,
			OldStatus:  existing.Status,
			NewStatus:  onu.Status,
			EventType:  "STATUS_CHANGE",
			Message:    existing.Status + " → " + onu.Status,
			CreatedAt:  now,
		}
		if err := s.eventRepo.Create(event); err != nil {
			log.Printf("[Scheduler] Failed to create event for %s: %v", customerKey, err)
		} else {
			eventsGenerated++
			log.Printf("[Event] %s: %s → %s", customerKey, existing.Status, onu.Status)

			// Broadcast real-time events
			ws.Broadcast("customer.status.changed", map[string]string{
				"customer_id": customerKey,
				"old_status":  existing.Status,
				"new_status":  onu.Status,
			})
			ws.Broadcast("event.created", event)
		}
	}

	// Update realtime record
	existing.Status = onu.Status
	existing.SignalRx = rx
	existing.SignalTx = tx
	existing.LastSeenAt = now
	existing.UpdatedAt = now
	if err := s.onuRepo.Upsert(existing); err != nil {
		log.Printf("[Scheduler] Failed to update ONU realtime for %s: %v", customerKey, err)
	}

	return eventsGenerated
}

// evaluateMassOutage checks if a PON has crossed the threshold for Mass Outage
func (s *PollingScheduler) evaluateMassOutage(olt *models.OLTDevice, ponName string, affectedCount int, totalCount int) {
	threshold := 0.3 // 30% Default
	if s.settings != nil {
		if conf, err := s.settings.GetSettings(); err == nil && conf.MassOutageThreshold > 0 {
			threshold = float64(conf.MassOutageThreshold) / 100.0
		}
	}

	if totalCount == 0 {
		return
	}

	percentage := (float64(affectedCount) / float64(totalCount)) * 100.0

	pon, err := s.ponRepo.FindOrCreate(olt.ID, ponName)
	if err != nil {
		log.Printf("[Scheduler] Error finding PON %s: %v", ponName, err)
		return
	}

	openAlert, err := s.alertRepo.FindOpenAlert(olt.ID, pon.ID)

	if percentage >= (threshold * 100.0) {
		if err == nil && openAlert != nil {
			// Update existing alert
			if openAlert.AffectedCount != affectedCount || openAlert.AffectedPercentage != percentage {
				openAlert.AffectedCount = affectedCount
				openAlert.AffectedPercentage = percentage
				s.alertRepo.Update(openAlert)
				ws.Broadcast("alert.updated", openAlert)
			}
		} else {
			// Create new alert
			newAlert := &models.MassOutageAlert{
				OLTID:              olt.ID,
				PONID:              pon.ID,
				AlertLevel:         "CRITICAL",
				AffectedCount:      affectedCount,
				AffectedPercentage: percentage,
				Status:             "OPEN",
				Message:            fmt.Sprintf("Mass outage detected (>=%.1f%% offline/LOS)", threshold*100.0),
				CreatedAt:          time.Now(),
			}
			s.alertRepo.Create(newAlert)
			ws.Broadcast("alert.created", newAlert)
			log.Printf("[Alert] Mass outage created for %s %s: %.1f%% affected", olt.Name, ponName, percentage)
		}
	} else {
		// Percentage is below threshold
		if err == nil && openAlert != nil {
			// Resolve existing alert
			openAlert.Status = "RESOLVED"
			openAlert.ResolvedAt = time.Now()
			openAlert.AffectedCount = affectedCount
			openAlert.AffectedPercentage = percentage
			openAlert.Message = fmt.Sprintf("Mass outage resolved (<%.1f%% offline/LOS)", threshold*100.0)
			s.alertRepo.Update(openAlert)
			ws.Broadcast("alert.resolved", openAlert)
			log.Printf("[Alert] Mass outage resolved for %s %s: %.1f%% affected", olt.Name, ponName, percentage)
		}
	}
}
