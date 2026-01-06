package database

import (
	"encoder/domain"
	"log"

	"github.com/jinzhu/gorm"
)

type Database struct {
	Db            *gorm.DB
	DSN           string
	DsnTest       string
	DbType        string
	DbTypeTest    string
	Debug         bool
	AutoMigrateDb bool
	Env           string
}

func NewDatabase() *Database {
	return &Database{}
}

func NewDatabaseTest() *gorm.DB {
	dbInstance := NewDatabase()
	dbInstance.Env = "Test"
	dbInstance.DbTypeTest = "sqlite3"
	dbInstance.DsnTest = ":memory:"
	dbInstance.AutoMigrateDb = true
	dbInstance.Debug = true

	connection, err := dbInstance.Connect()
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	return connection
}

func (d *Database) Connect() (*gorm.DB, error) {
	var err error
	if d.Env == "Test" {
		d.Db, err = gorm.Open(d.DbTypeTest, d.DsnTest)
	} else {
		d.Db, err = gorm.Open(d.DbType, d.DSN)
	}
	if err != nil {
		return nil, err
	}

	if d.Debug {
		d.Db.LogMode(true)
	}

	if d.AutoMigrateDb {
		d.Db.AutoMigrate(&domain.Video{}, &domain.Job{})
		d.Db.Model(&domain.Job{}).AddForeignKey("video_id", "videos(id)", "CASCADE", "CASCADE")
	}
	return d.Db, nil
}
