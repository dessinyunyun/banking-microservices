package test

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// SqlMockContext bertindak sebagai penyedia method context bawaan Go dan koneksi DB
type SqlMockContext struct {
	context.Context
	db     *gorm.DB
	dbMock sqlmock.Sqlmock
}

func NewSqlMockContext() *SqlMockContext {
	return &SqlMockContext{
		Context: context.Background(),
	}
}

func (c *SqlMockContext) InitMockDB(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %s", err)
	}

	// === JAWAB QUERY OTOMATIS GORM MYSQL DI SINI ===
	// GORM MySQL selalu mengecek versi server saat inisialisasi awal.
	// Kita sediakan row palsu berisi string versi MySQL (misal: 8.0.30)
	versionRows := sqlmock.NewRows([]string{"VERSION()"}).AddRow("8.0.30")
	mock.ExpectQuery(`SELECT VERSION\(\)`).WillReturnRows(versionRows)
	// ===============================================

	dialector := mysql.New(mysql.Config{
		Conn: db,
	})

	gormDb, err := gorm.Open(dialector, &gorm.Config{
		NamingStrategy: schema.NamingStrategy{SingularTable: true},
	})
	if err != nil {
		t.Fatalf("failed to open gorm: %s", err) // Line 37 yang error tadi
	}

	c.db = gormDb
	c.dbMock = mock
}

func (c *SqlMockContext) GetDB() *gorm.DB            { return c.db }
func (c *SqlMockContext) GetDbMock() sqlmock.Sqlmock { return c.dbMock }

// Implementasi default untuk method lifecycle
func (c *SqlMockContext) BeforeEach(t *testing.T) {}
func (c *SqlMockContext) AfterEach(t *testing.T) {
	if c.dbMock != nil {
		_ = c.dbMock.ExpectationsWereMet()
	}
}
func (c *SqlMockContext) Setup()    {}
func (c *SqlMockContext) Teardown() {}
