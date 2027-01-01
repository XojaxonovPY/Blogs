package db

import (
	"errors"
	"strings"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

var (
	ErrNotFound     = errors.New("Record not found")
	ErrDuplicate    = errors.New("Record already exists")
	ErrForeignKey   = errors.New("Related record not found or is in use")
	ErrInvalidInput = errors.New("Invalid or missing required field")
)

type ErrorTranslatorPlugin struct{}

func (p *ErrorTranslatorPlugin) Name() string {
	return "error_translator"
}

func (p *ErrorTranslatorPlugin) Initialize(db *gorm.DB) error {
	_ = db.Callback().Create().After("gorm:create").Register("translate_create_err", translateError)
	_ = db.Callback().Update().After("gorm:update").Register("translate_update_err", translateError)
	_ = db.Callback().Delete().After("gorm:delete").Register("translate_delete_err", translateError)
	_ = db.Callback().Query().After("gorm:query").Register("translate_query_err", translateError)
	return nil
}

func translateError(tx *gorm.DB) {
	if tx.Error == nil {
		return
	}

	err := tx.Error

	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		tx.Error = ErrNotFound
		return
	case errors.Is(err, gorm.ErrDuplicatedKey):
		tx.Error = ErrDuplicate
		return
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		tx.Error = ErrForeignKey
		return
	}

	if mysqlErr, ok := errors.AsType[*mysql.MySQLError](err); ok {
		switch mysqlErr.Number {
		case 1062: // ER_DUP_ENTRY (Duplicate entry for key)
			tx.Error = ErrDuplicate
		case 1451, 1452: // ER_ROW_IS_REFERENCED_2 / ER_NO_REFERENCED_ROW_2 (Foreign key violation)
			tx.Error = ErrForeignKey
		case 1048, 1364: // ER_BAD_NULL_ERROR (Column cannot be null) / ER_NO_DEFAULT_FOR_FIELD
			tx.Error = ErrInvalidInput
		case 1406: // ER_DATA_TOO_LONG (Data too long for column / VARCHAR overflow)
			tx.Error = ErrInvalidInput
		case 3819: // ER_CHECK_CONSTRAINT_VIOLATED (MySQL 8.0+ CHECK constraint)
			tx.Error = ErrInvalidInput
		}
	}

	errMsg := err.Error()
	if strings.Contains(errMsg, "UNIQUE constraint failed") {
		tx.Error = ErrDuplicate
	} else if strings.Contains(errMsg, "NOT NULL constraint failed") {
		tx.Error = ErrInvalidInput
	} else if strings.Contains(errMsg, "FOREIGN KEY constraint failed") {
		tx.Error = ErrForeignKey
	}
}
