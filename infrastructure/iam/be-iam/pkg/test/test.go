package test

import (
	"context"
	"fmt"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/gorm"
)

// TestContext mencakup framework siklus hidup testing sekaligus context.Context bawaan Go
type TestContext interface {
	context.Context
	BeforeEach(t *testing.T)
	AfterEach(t *testing.T)
	Setup()
	Teardown()
}

// DatabaseRepository menyalurkan koneksi DB mock ke runner test Anda
type DatabaseRepository interface {
	GetDB() *gorm.DB
	GetDbMock() sqlmock.Sqlmock
}

// TestWrapper mengeksekusi test runner generic T yang memenuhi kontrak TestContext
func TestWrapper[T TestContext](ctx T, fn func(t *testing.T, c T)) func(t *testing.T) {
	return func(t *testing.T) {
		// Jalankan inisialisasi DB Mock secara otomatis jika struct mengimplementasikannya
		if dbRepo, ok := any(ctx).(interface{ InitMockDB(t *testing.T) }); ok {
			dbRepo.InitMockDB(t)
		}

		ctx.BeforeEach(t)
		ctx.Setup()

		defer func() {
			ctx.Teardown()
			ctx.AfterEach(t)
		}()

		fn(t, ctx)
	}
}

// InsertSQLStatement helper regex pencocokan tabel SQL
func InsertSQLStatement(table string) string {
	return fmt.Sprintf("INSERT INTO `%s`", table)
}
