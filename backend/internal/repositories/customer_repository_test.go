package repositories_test

import (
	"testing"
	"time"

	"broadband-gis/internal/models"
	"broadband-gis/internal/repositories"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB() {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	db.Migrator().DropTable(
		&models.ONURealtime{},
		&models.Customer{},
		&models.PONPort{},
		&models.OLTDevice{},
	)

	db.AutoMigrate(
		&models.OLTDevice{},
		&models.PONPort{},
		&models.Customer{},
		&models.ONURealtime{},
	)

	repositories.DB = db
}

func createTestNetwork(t *testing.T, isActive bool, lastConnectedAt time.Time, ponName string) (models.OLTDevice, models.PONPort) {
	olt := models.OLTDevice{
		Name:              "OLT " + ponName,
		Vendor:            "ZTE",
		IPAddress:         "192.0.2." + ponName,
		Port:              22,
		Username:          "admin",
		PasswordEncrypted: "secret",
		IsActive:          isActive,
		LastConnectedAt:   lastConnectedAt,
	}
	assert.NoError(t, repositories.DB.Create(&olt).Error)

	pon := models.PONPort{
		OLTID:   olt.ID,
		PONName: ponName,
	}
	assert.NoError(t, repositories.DB.Create(&pon).Error)

	return olt, pon
}

func TestCustomerRepository_CreateAndFind(t *testing.T) {
	setupTestDB()
	repo := repositories.NewCustomerRepository()
	_, pon := createTestNetwork(t, true, time.Now(), "1")

	cust := &models.Customer{
		CustomerID:      "C001",
		Name:            "Test Customer",
		OLTID:           pon.OLTID,
		PONID:           pon.ID,
		ONUID:           "1",
		ONUSerialNumber: "SN123",
	}

	err := repo.Create(cust)
	assert.NoError(t, err)
	assert.NotZero(t, cust.ID)

	found, err := repo.FindByID(cust.ID)
	assert.NoError(t, err)
	assert.Equal(t, "C001", found.CustomerID)
	assert.Equal(t, "Test Customer", found.Name)

	foundByCID, err := repo.FindByCustomerID("C001")
	assert.NoError(t, err)
	assert.Equal(t, cust.ID, foundByCID.ID)

	foundBySN, err := repo.FindByONUSN("SN123")
	assert.NoError(t, err)
	assert.Equal(t, cust.ID, foundBySN.ID)
}

func TestCustomerRepository_FindAllOnlyReturnsConnectedOLTCustomers(t *testing.T) {
	setupTestDB()
	repo := repositories.NewCustomerRepository()
	_, connectedPON := createTestNetwork(t, true, time.Now(), "1")
	_, disconnectedPON := createTestNetwork(t, false, time.Now(), "2")
	_, unknownPON := createTestNetwork(t, true, time.Time{}, "3")

	repo.Create(&models.Customer{CustomerID: "C1", Name: "Alpha", OLTID: connectedPON.OLTID, PONID: connectedPON.ID, ONUID: "1"})
	repo.Create(&models.Customer{CustomerID: "C2", Name: "Beta", OLTID: disconnectedPON.OLTID, PONID: disconnectedPON.ID, ONUID: "2"})
	repo.Create(&models.Customer{CustomerID: "C3", Name: "Gamma", OLTID: unknownPON.OLTID, PONID: unknownPON.ID, ONUID: "3"})

	filter := repositories.CustomerFilter{}
	customers, total, err := repo.FindAll(10, 0, filter)

	assert.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, customers, 1)
	assert.Equal(t, "C1", customers[0].CustomerID)
}

func TestCustomerRepository_FindByIDExcludesDisconnectedOLTCustomers(t *testing.T) {
	setupTestDB()
	repo := repositories.NewCustomerRepository()
	_, disconnectedPON := createTestNetwork(t, false, time.Now(), "2")

	cust := &models.Customer{CustomerID: "C2", Name: "Beta", OLTID: disconnectedPON.OLTID, PONID: disconnectedPON.ID, ONUID: "2"}
	assert.NoError(t, repo.Create(cust))

	_, err := repo.FindByID(cust.ID)
	assert.Error(t, err)
}

func TestCustomerRepository_UpdateAndDelete(t *testing.T) {
	setupTestDB()
	repo := repositories.NewCustomerRepository()
	_, pon := createTestNetwork(t, true, time.Now(), "1")

	cust := &models.Customer{CustomerID: "C1", Name: "Alpha", OLTID: pon.OLTID, PONID: pon.ID, ONUID: "3"}
	repo.Create(cust)

	cust.Name = "Omega"
	err := repo.Update(cust)
	assert.NoError(t, err)

	updated, _ := repo.FindByID(cust.ID)
	assert.Equal(t, "Omega", updated.Name)

	err = repo.Delete(cust.ID)
	assert.NoError(t, err)

	_, err = repo.FindByID(cust.ID)
	assert.Error(t, err) // Should be not found
}
