package db

import (
	"fmt"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func ConnectionDB(dsn *string) (*gorm.DB, error) {
	dialector := gorm.Dialector(nil)
	logging := logger.Default.LogMode(logger.Info)
	if dsn != nil {
		dialector = mysql.Open(*dsn)
	} else {
		dialector = sqlite.Open("test.db?_fk=1")
	}
	database, err := gorm.Open(dialector, &gorm.Config{Logger: logging, TranslateError: true})
	if err != nil {
		return nil, err
	}
	sqlDB, err := database.DB()
	if err != nil {
		return nil, err
	}
	if err := database.Use(&ErrorTranslatorPlugin{}); err != nil {
		return nil, err
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)
	sqlDB.SetConnMaxIdleTime(time.Minute * 5)
	err = database.AutoMigrate(
		&User{}, &City{}, &Follow{},
		&Badge{}, &Notification{}, &Session{},
		&Blog{}, &BlogComment{}, &BlogImage{},
		&BlogSave{}, &Like{},
	)
	if err != nil {
		return nil, err
	}
	return database, nil
}

type IdColum struct {
	Id uint `gorm:"primaryKey;autoIncrement" json:"id"`
}

type TimeColumns struct {
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func Join(fromTable, joinField, joinedField string) string {
	return fmt.Sprintf("LEFT JOIN %s on %s.%s=%s", fromTable, fromTable, joinField, joinedField)
}
