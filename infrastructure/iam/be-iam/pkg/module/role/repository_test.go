package role

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/brianvoe/gofakeit/v7"
	gormmodel "github.com/dessinyunyun/go-common/gormx/model"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/dessinyunyun/iam/pkg/test"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

type repoContext struct {
	*test.SqlMockContext
	repo Repository
}

func (c *repoContext) InitMockDB(t *testing.T) {
	c.SqlMockContext = test.NewSqlMockContext()
	c.SqlMockContext.InitMockDB(t)
}

func (c *repoContext) BeforeEach(t *testing.T) {
	if c.repo == nil {
		c.repo = NewRepository(c.GetDB())
	}
}

// ==========================================
// TEST CREATE
// ==========================================
func Test_repository_Create(t *testing.T) {
	t.Run("given valid data, then success", test.TestWrapper(&repoContext{}, func(t *testing.T, c *repoContext) {
		c.GetDbMock().ExpectBegin()
		c.GetDbMock().ExpectExec(string(test.InsertSQLStatement("role"))).
			WillReturnResult(sqlmock.NewResult(1, 1))
		c.GetDbMock().ExpectCommit()

		m := &entity.RoleDto{
			Fields: gormmodel.Fields{
				ID: gofakeit.UUID(),
			},
			Name:        gofakeit.Name(),
			Description: gofakeit.Sentence(10),
		}

		res, err := c.repo.Create(c, m)
		assert.NoError(t, err)
		assert.NotNil(t, res)
	}))

	t.Run("given database error, then return error", test.TestWrapper(&repoContext{}, func(t *testing.T, c *repoContext) {
		c.GetDbMock().ExpectBegin()
		c.GetDbMock().ExpectExec(string(test.InsertSQLStatement("role"))).
			WillReturnError(errors.New("duplicate key error"))
		c.GetDbMock().ExpectRollback()

		m := &entity.RoleDto{
			Name: gofakeit.Name(),
		}

		res, err := c.repo.Create(c, m)
		assert.Error(t, err)
		assert.Nil(t, res)
	}))
}

// ==========================================
// TEST FIND BY NAME
// ==========================================
func Test_repository_FindByName(t *testing.T) {
	t.Run("given existing name, then return single matching record Dto", test.TestWrapper(&repoContext{}, func(t *testing.T, c *repoContext) {
		name := gofakeit.Name()
		id := gofakeit.UUID()
		rows := sqlmock.NewRows([]string{"id", "name"}).AddRow(id, name)

		// DISESUAIKAN: Menggunakan backtick ` dan placeholder ? sesuai log real GORM kamu
		expectedSQL := "SELECT * FROM `role` WHERE name = ? AND `role`.`deleted_at` IS NULL ORDER BY `role`.`id` LIMIT ?"
		c.GetDbMock().ExpectQuery(regexp.QuoteMeta(expectedSQL)).
			WithArgs(name, 1).
			WillReturnRows(rows)

		res, err := c.repo.FindByName(c, name)
		assert.NoError(t, err)
		if assert.NotNil(t, res) { // Ditambahkan guard-if agar tidak panic jika nil
			assert.Equal(t, name, res.Name)
		}
	}))

	t.Run("given non-existing name, then return gorm.ErrRecordNotFound", test.TestWrapper(&repoContext{}, func(t *testing.T, c *repoContext) {
		name := gofakeit.Name()

		expectedSQL := "SELECT * FROM `role` WHERE name = ? AND `role`.`deleted_at` IS NULL ORDER BY `role`.`id` LIMIT ?"
		c.GetDbMock().ExpectQuery(regexp.QuoteMeta(expectedSQL)).
			WithArgs(name, 1).
			WillReturnError(gorm.ErrRecordNotFound)

		res, err := c.repo.FindByName(c, name)
		assert.Error(t, err)
		assert.True(t, errors.Is(err, gorm.ErrRecordNotFound))
		assert.Nil(t, res)
	}))

	t.Run("given query system failure error, then return raw database error", test.TestWrapper(&repoContext{}, func(t *testing.T, c *repoContext) {
		name := gofakeit.Name()
		dbErr := errors.New("connection reset by peer")

		expectedSQL := "SELECT * FROM `role` WHERE name = ? AND `role`.`deleted_at` IS NULL ORDER BY `role`.`id` LIMIT ?"
		c.GetDbMock().ExpectQuery(regexp.QuoteMeta(expectedSQL)).
			WithArgs(name, 1).
			WillReturnError(dbErr)

		res, err := c.repo.FindByName(c, name)
		assert.Error(t, err)
		assert.Equal(t, dbErr, err)
		assert.Nil(t, res)
	}))
}

// ==========================================
// TEST DELETE
// ==========================================
func Test_repository_Delete(t *testing.T) {
	t.Run("given valid ID, then perform soft-delete statement successfully", test.TestWrapper(&repoContext{}, func(t *testing.T, c *repoContext) {
		id := gofakeit.UUID()

		c.GetDbMock().ExpectBegin()
		// PERBAIKAN: Menggunakan `?` untuk set deleted_at, dan loloskan regex untuk statemen
		c.GetDbMock().ExpectExec("UPDATE `role` SET `deleted_at`=\\? WHERE id = \\? AND `role`.`deleted_at` IS NULL").
			WithArgs(sqlmock.AnyArg(), id). // Argumen 1: Timestamp GORM, Argumen 2: ID
			WillReturnResult(sqlmock.NewResult(1, 1))
		c.GetDbMock().ExpectCommit()

		err := c.repo.Delete(c, id)
		assert.NoError(t, err)
	}))

	t.Run("given database transaction error, then return error stack trace", test.TestWrapper(&repoContext{}, func(t *testing.T, c *repoContext) {
		id := gofakeit.UUID()
		dbErr := errors.New("lock wait timeout exceeded")

		c.GetDbMock().ExpectBegin()
		c.GetDbMock().ExpectExec("UPDATE `role` SET `deleted_at`=\\? WHERE id = \\? AND `role`.`deleted_at` IS NULL").
			WithArgs(sqlmock.AnyArg(), id). // Argumen 1: Timestamp GORM, Argumen 2: ID
			WillReturnError(dbErr)
		c.GetDbMock().ExpectRollback()

		err := c.repo.Delete(c, id)
		assert.Error(t, err)
		assert.Equal(t, dbErr, err)
	}))
}

// ==========================================
// TEST VALIDATE ROLE WITHOUT USER
// ==========================================
func Test_repository_ValidateRoleWithoutUser(t *testing.T) {
	t.Run("given id with no active relation usage, then return count zero", test.TestWrapper(&repoContext{}, func(t *testing.T, c *repoContext) {
		id := gofakeit.UUID()
		countRow := sqlmock.NewRows([]string{"count"}).AddRow(0)

		expectedSQL := "SELECT count(*) FROM user_has_role uhr JOIN user u ON uhr.user_id = u.id WHERE uhr.role_id = ? AND uhr.deleted_at IS NULL AND u.deleted_at IS NULL"
		c.GetDbMock().ExpectQuery(regexp.QuoteMeta(expectedSQL)).
			WithArgs(id).
			WillReturnRows(countRow)

		count, err := c.repo.ValidateRoleWithoutUser(c, id)
		assert.NoError(t, err)
		assert.Equal(t, int64(0), count)
	}))

	t.Run("given operational database error, then return count zero along with error", test.TestWrapper(&repoContext{}, func(t *testing.T, c *repoContext) {
		id := gofakeit.UUID()
		dbErr := errors.New("table user_has_role does not exist")

		expectedSQL := "SELECT count(*) FROM user_has_role uhr JOIN user u ON uhr.user_id = u.id WHERE uhr.role_id = ? AND uhr.deleted_at IS NULL AND u.deleted_at IS NULL"
		c.GetDbMock().ExpectQuery(regexp.QuoteMeta(expectedSQL)).
			WithArgs(id).
			WillReturnError(dbErr)

		count, err := c.repo.ValidateRoleWithoutUser(c, id)
		assert.Error(t, err)
		assert.Equal(t, int64(0), count)
		assert.Equal(t, dbErr, err)
	}))
}

// ==========================================
// TEST FIND ALL (PAGINATION)
// ==========================================
func Test_repository_FindAll(t *testing.T) {
	t.Run("given no filter parameters, return matching lists with count", test.TestWrapper(&repoContext{}, func(t *testing.T, c *repoContext) {
		filter := &entity.RoleFilterDto{}

		roleRows := sqlmock.NewRows([]string{"id", "name"}).
			AddRow("1", "admin").
			AddRow("2", "user")
		countRows := sqlmock.NewRows([]string{"count"}).AddRow(2)

		c.GetDbMock().ExpectQuery("SELECT count\\(\\*\\) FROM `role`").WillReturnRows(countRows)
		c.GetDbMock().ExpectQuery("(?s)SELECT role\\.\\*.*FROM `role`").WithArgs(sqlmock.AnyArg()).WillReturnRows(roleRows)
		c.GetDbMock().MatchExpectationsInOrder(false)

		res, err := c.repo.FindAll(context.Background(), filter)
		assert.NoError(t, err)
		assert.NotNil(t, res)
		if res != nil {
			assert.Len(t, res.Data, 2)
		}
	}))

	t.Run("given name explicit criteria filter, append query argument correctly", test.TestWrapper(&repoContext{}, func(t *testing.T, c *repoContext) {
		filter := &entity.RoleFilterDto{Name: "superadmin"}

		roleRows := sqlmock.NewRows([]string{"id", "name"}).AddRow("1", "superadmin")
		countRows := sqlmock.NewRows([]string{"count"}).AddRow(1)

		expectedCountSQL := "SELECT count\\(\\*\\) FROM `role` WHERE name = \\? AND `role`.`deleted_at` IS NULL"
		expectedSelectSQL := "(?s)SELECT role\\.\\*.*FROM `role` WHERE name = \\? AND `role`\\.`deleted_at` IS NULL"

		c.GetDbMock().ExpectQuery(expectedCountSQL).
			WithArgs("superadmin").
			WillReturnRows(countRows)

		c.GetDbMock().ExpectQuery(expectedSelectSQL).
			WithArgs("superadmin", sqlmock.AnyArg()).
			WillReturnRows(roleRows)

		c.GetDbMock().MatchExpectationsInOrder(false)

		res, err := c.repo.FindAll(context.Background(), filter)
		assert.NoError(t, err)
		assert.NotNil(t, res)
	}))

	t.Run("given core internal generic pagination error, then break and abort immediately", test.TestWrapper(&repoContext{}, func(t *testing.T, c *repoContext) {
		filter := &entity.RoleFilterDto{}
		dbErr := errors.New("pagination hardware out of memory")

		c.GetDbMock().ExpectQuery("SELECT count\\(\\*\\) FROM `role`").WillReturnError(dbErr)

		res, err := c.repo.FindAll(context.Background(), filter)
		assert.Error(t, err)
		assert.Nil(t, res)
	}))
}
