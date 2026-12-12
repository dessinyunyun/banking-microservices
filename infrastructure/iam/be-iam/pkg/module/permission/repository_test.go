package permission

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestRepositoryRawLookupErrors(t *testing.T) {
	for _, cause := range []error{gorm.ErrRecordNotFound, errors.New("PRIVATE database failure")} {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatal(err)
		}
		orm, err := gorm.Open(mysql.New(mysql.Config{Conn: db, SkipInitializeWithVersion: true}), &gorm.Config{DisableAutomaticPing: true, Logger: logger.Discard})
		if err != nil {
			t.Fatal(err)
		}
		mock.ExpectQuery("SELECT").WillReturnError(cause)
		_, err = NewRepository(orm).FindByID(context.Background(), "missing")
		if err != cause {
			t.Fatalf("raw cause replaced: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
		_ = db.Close()
	}
}
