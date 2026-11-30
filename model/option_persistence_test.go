package model

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func useOptionPersistenceDB(t *testing.T) *gorm.DB {
	t.Helper()
	previousDB := DB
	previousType := common.MainDatabaseType()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&Option{}))
	DB = db
	common.SetMainDatabaseType(common.DatabaseTypeSQLite)
	t.Cleanup(func() {
		DB = previousDB
		common.SetMainDatabaseType(previousType)
	})
	return db
}

func TestUpdateOptionReturnsDatabaseErrorWithoutUpdatingRuntimeState(t *testing.T) {
	db := useOptionPersistenceDB(t)
	previousMap := common.OptionMap
	previousFrom := common.SMTPFrom
	t.Cleanup(func() {
		common.OptionMap = previousMap
		common.SMTPFrom = previousFrom
	})
	common.OptionMap = map[string]string{"SMTPFrom": "old@example.com"}
	common.SMTPFrom = "old@example.com"
	require.NoError(t, db.Create(&Option{Key: "SMTPFrom", Value: "old@example.com"}).Error)
	require.NoError(t, db.Exec(`
		CREATE TRIGGER fail_option_update
		BEFORE UPDATE ON options
		BEGIN
			SELECT RAISE(ABORT, 'forced option write failure');
		END;
	`).Error)

	err := UpdateOption("SMTPFrom", "new@example.com")

	require.Error(t, err)
	assert.Equal(t, "old@example.com", requireOptionValue(t, db, "SMTPFrom"))
	assert.Equal(t, "old@example.com", common.OptionMap["SMTPFrom"])
	assert.Equal(t, "old@example.com", common.SMTPFrom)
}

func TestUpdateOptionReturnsDatabaseCreateErrorWithoutUpdatingRuntimeState(t *testing.T) {
	db := useOptionPersistenceDB(t)
	previousMap := common.OptionMap
	previousFrom := common.SMTPFrom
	t.Cleanup(func() {
		common.OptionMap = previousMap
		common.SMTPFrom = previousFrom
	})
	common.OptionMap = map[string]string{"SMTPFrom": "old@example.com"}
	common.SMTPFrom = "old@example.com"
	require.NoError(t, db.Exec(`
		CREATE TRIGGER fail_option_insert
		BEFORE INSERT ON options
		BEGIN
			SELECT RAISE(ABORT, 'forced option insert failure');
		END;
	`).Error)

	err := UpdateOption("SMTPFrom", "new@example.com")

	require.Error(t, err)
	var option Option
	assert.ErrorIs(t, db.Where(&Option{Key: "SMTPFrom"}).First(&option).Error, gorm.ErrRecordNotFound)
	assert.Equal(t, "old@example.com", common.OptionMap["SMTPFrom"])
	assert.Equal(t, "old@example.com", common.SMTPFrom)
}

func TestUpdateOptionRollsBackNewOptionWhenSaveFails(t *testing.T) {
	db := useOptionPersistenceDB(t)
	previousMap := common.OptionMap
	previousFrom := common.SMTPFrom
	t.Cleanup(func() {
		common.OptionMap = previousMap
		common.SMTPFrom = previousFrom
	})
	common.OptionMap = map[string]string{"SMTPFrom": "old@example.com"}
	common.SMTPFrom = "old@example.com"
	require.NoError(t, db.Exec(`
		CREATE TRIGGER fail_option_update
		BEFORE UPDATE ON options
		BEGIN
			SELECT RAISE(ABORT, 'forced option write failure');
		END;
	`).Error)

	err := UpdateOption("SMTPFrom", "new@example.com")

	require.Error(t, err)
	var option Option
	assert.ErrorIs(t, db.Where(&Option{Key: "SMTPFrom"}).First(&option).Error, gorm.ErrRecordNotFound)
	assert.Equal(t, "old@example.com", common.OptionMap["SMTPFrom"])
	assert.Equal(t, "old@example.com", common.SMTPFrom)
}

func TestInitOptionMapUsesSMTPEnvironmentDefaults(t *testing.T) {
	useOptionPersistenceDB(t)
	previousMap := common.OptionMap
	previousServer := common.SMTPServer
	previousPort := common.SMTPPort
	previousAccount := common.SMTPAccount
	previousFrom := common.SMTPFrom
	previousToken := common.SMTPToken
	t.Cleanup(func() {
		common.OptionMap = previousMap
		common.SMTPServer = previousServer
		common.SMTPPort = previousPort
		common.SMTPAccount = previousAccount
		common.SMTPFrom = previousFrom
		common.SMTPToken = previousToken
	})
	common.SMTPServer = "smtp.example.com"
	common.SMTPPort = 465
	common.SMTPAccount = "account@example.com"
	common.SMTPFrom = "sender@example.com"
	common.SMTPToken = "secret"

	InitOptionMap()

	assert.Equal(t, "smtp.example.com", common.OptionMap["SMTPServer"])
	assert.Equal(t, "465", common.OptionMap["SMTPPort"])
	assert.Equal(t, "account@example.com", common.OptionMap["SMTPAccount"])
	assert.Equal(t, "sender@example.com", common.OptionMap["SMTPFrom"])
	assert.Equal(t, "secret", common.OptionMap["SMTPToken"])
}
