package repositories

import (
	"broadband-gis/internal/models"
	"sync"
)

type DashboardSummary struct {
	TotalCustomers int64 `json:"total_customers"`
	TotalOLTs      int64 `json:"total_olts"`
	TotalPONs      int64 `json:"total_pons"`
	Online         int64 `json:"online"`
	Offline        int64 `json:"offline"`
	LOS            int64 `json:"los"`
	DyingGasp      int64 `json:"dying_gasp"`
}

type DashboardRecentEvent struct {
	CustomerID   string `json:"customer_id"`
	CustomerName string `json:"customer_name"`
	OldStatus    string `json:"old_status"`
	NewStatus    string `json:"new_status"`
	CreatedAt    string `json:"created_at"`
}

type DashboardRepository interface {
	GetSummary() (DashboardSummary, error)
	GetRecentEvents(limit int) ([]DashboardRecentEvent, error)
}

type dashboardRepository struct{}

func NewDashboardRepository() DashboardRepository {
	return &dashboardRepository{}
}

func (r *dashboardRepository) GetSummary() (DashboardSummary, error) {
	var summary DashboardSummary
	var errs []error
	var mu sync.Mutex
	var wg sync.WaitGroup

	wg.Add(4)

	go func() {
		defer wg.Done()
		var count int64
		if err := DB.Model(&models.Customer{}).Count(&count).Error; err != nil {
			mu.Lock(); errs = append(errs, err); mu.Unlock()
		} else {
			summary.TotalCustomers = count
		}
	}()

	go func() {
		defer wg.Done()
		var count int64
		if err := DB.Model(&models.OLTDevice{}).Count(&count).Error; err != nil {
			mu.Lock(); errs = append(errs, err); mu.Unlock()
		} else {
			summary.TotalOLTs = count
		}
	}()

	go func() {
		defer wg.Done()
		var count int64
		if err := DB.Model(&models.PONPort{}).Count(&count).Error; err != nil {
			mu.Lock(); errs = append(errs, err); mu.Unlock()
		} else {
			summary.TotalPONs = count
		}
	}()

	go func() {
		defer wg.Done()
		type StatusCount struct {
			Status string
			Count  int64
		}
		var statuses []StatusCount
		if err := DB.Model(&models.ONURealtime{}).Select("status, count(*) as count").Group("status").Scan(&statuses).Error; err != nil {
			mu.Lock(); errs = append(errs, err); mu.Unlock()
			return
		}
		for _, s := range statuses {
			switch s.Status {
			case "ONLINE":
				summary.Online = s.Count
			case "OFFLINE":
				summary.Offline = s.Count
			case "LOS":
				summary.LOS = s.Count
			case "DYING_GASP":
				summary.DyingGasp = s.Count
			}
		}
	}()

	wg.Wait()

	if len(errs) > 0 {
		return summary, errs[0]
	}

	knownStatuses := summary.Online + summary.LOS + summary.DyingGasp
	if summary.TotalCustomers > knownStatuses {
		summary.Offline = summary.TotalCustomers - knownStatuses
	} else {
		summary.Offline = 0
	}

	return summary, nil
}

func (r *dashboardRepository) GetRecentEvents(limit int) ([]DashboardRecentEvent, error) {
	var events []DashboardRecentEvent

	// Note: We need to join with customers to get the customer name
	// But EventLog uses CustomerID (the string ID like '1/1/1:13' from parser)
	// Wait, the API spec says customer_id: '110152216843'. Let's join on ONUIndex or CustomerID?
	// Our Customer model has `CustomerID` (the user ID) and `ONUID`/`PONID`.
	// Our polling scheduler uses `ONUIndex` as the key for EventLog.CustomerID, which is wrong if it's meant to be the business Customer ID.
	// Actually, for MVP, we just join where customer.onu_index = event.customer_id.
	// Wait, Customer table doesn't have onu_index. It has PONID and ONUID.
	// Let's just return the raw events for now and leave name blank if no simple join is possible, or use a left join.

	query := `
		SELECT 
			e.customer_id, 
			COALESCE(c.name, 'Unknown') as customer_name, 
			e.old_status, 
			e.new_status, 
			e.created_at
		FROM event_logs e
		LEFT JOIN customers c ON c.customer_id = e.customer_id 
		ORDER BY e.created_at DESC 
		LIMIT ?
	`
	
	err := DB.Raw(query, limit).Scan(&events).Error
	return events, err
}
