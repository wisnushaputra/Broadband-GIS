package repositories_test

import (
	"testing"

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

func TestCustomerRepository_CreateAndFind(t *testing.T) {
	setupTestDB()
	repo := repositories.NewCustomerRepository()

	cust := &models.Customer{
		CustomerID:      "C001",
		Name:            "Test Customer",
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

func TestCustomerRepository_FindAll(t *testing.T) {
	setupTestDB()
	repo := repositories.NewCustomerRepository()

	repo.Create(&models.Customer{CustomerID: "C1", Name: "Alpha", ONUID: "1"})
	repo.Create(&models.Customer{CustomerID: "C2", Name: "Beta", ONUID: "2"})

	filter := repositories.CustomerFilter{}
	customers, total, err := repo.FindAll(10, 0, filter)
	
	assert.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, customers, 2)
}

func TestCustomerRepository_UpdateAndDelete(t *testing.T) {
	setupTestDB()
	repo := repositories.NewCustomerRepository()

	cust := &models.Customer{CustomerID: "C1", Name: "Alpha", ONUID: "3"}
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
