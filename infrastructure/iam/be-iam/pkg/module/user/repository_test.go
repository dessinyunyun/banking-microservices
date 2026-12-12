package user

import (
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"

	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/dessinyunyun/iam/pkg/test"
)

type repoContext struct {
	*test.SqlMockContext // Meng-embed ini secara otomatis mewarisi seluruh method Context, DB, dan Lifecycle Hooks
	repo                 Repository
}

// Inisialisasi DB Mock lokal ke dalam struct context
func (c *repoContext) InitMockDB(t *testing.T) {
	c.SqlMockContext = test.NewSqlMockContext()
	c.SqlMockContext.InitMockDB(t)
}

func (c *repoContext) BeforeEach(t *testing.T) {
	if c.repo == nil {
		c.repo = NewRepository(c.GetDB())
	}
}

func Test_repository_Create(t *testing.T) {
	// Jalankan test. T (type *repoContext) sekarang 100% memenuhi kontrak test.TestContext lokal
	t.Run("given correct data, then user successfully created", test.TestWrapper(&repoContext{}, func(t *testing.T, c *repoContext) {
		c.GetDbMock().ExpectBegin()
		c.GetDbMock().ExpectExec(string(test.InsertSQLStatement("user"))).WillReturnResult(sqlmock.NewResult(1, 1))
		c.GetDbMock().ExpectCommit()

		// Oper objek 'c' langsung sebagai context.Context untuk method Create
		result, err := c.repo.Create(c, &entity.UserDto{
			Username: gofakeit.Username(),
		})
		assert.NoError(t, err)
		assert.NotNil(t, result)
	}))

	t.Run("given database error, then return error", test.TestWrapper(&repoContext{}, func(t *testing.T, c *repoContext) {
		c.GetDbMock().ExpectBegin()
		c.GetDbMock().ExpectExec(string(test.InsertSQLStatement("user"))).WillReturnError(gofakeit.ErrorDatabase())
		c.GetDbMock().ExpectRollback()

		result, err := c.repo.Create(c, &entity.UserDto{
			Username: gofakeit.Username(),
		})
		assert.Error(t, err)
		assert.Nil(t, result)
	}))
}

func Test_repository_FindByID(t *testing.T) {
	t.Run("given id user, then valid user", test.TestWrapper(&repoContext{}, func(t *testing.T, c *repoContext) {
		id := gofakeit.UUID()
		rows := sqlmock.NewRows([]string{"id", "username"}).AddRow(id, gofakeit.Username())

		// 1. Definisikan Regex yang fleksibel agar lolos klausa deleted_at dan LIMIT 1 bawaan GORM
		// Kita gunakan regexp.QuoteMeta pada string dasar, lalu tambahkan ".*" di ujungnya
		expectedSQL := regexp.QuoteMeta("SELECT * FROM `user` WHERE id = ?") + ".*"

		// 2. Berikan argumen yang sesuai. GORM mengirim (id, 1) karena ada LIMIT 1 di akhir query.
		c.GetDbMock().
			ExpectQuery(expectedSQL).
			WithArgs(id, 1). // Sediakan angka 1 untuk slot LIMIT ?
			WillReturnRows(rows)
		c.GetDbMock().
			ExpectQuery(regexp.QuoteMeta("SELECT * FROM `user_has_role` WHERE `user_has_role`.`user_id` = ? AND `user_has_role`.`deleted_at` IS NULL")).
			WithArgs(id).
			WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "role_id"}))

		result, err := c.repo.FindByID(c, id)

		assert.NoError(t, err)
		assert.NotNil(t, result)
	}))
}
