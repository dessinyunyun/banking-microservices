package user_has_role

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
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
	t.Run("given valid data, then success", test.TestWrapper(&repoContext{}, func(t *testing.T, c *repoContext) {
		c.GetDbMock().ExpectBegin()
		c.GetDbMock().ExpectExec(string(test.InsertSQLStatement("user_has_role"))).WillReturnResult(sqlmock.NewResult(1, 1))
		c.GetDbMock().ExpectCommit()

	}))

	t.Run("given database error, then return error", test.TestWrapper(&repoContext{}, func(t *testing.T, c *repoContext) {
	}))
}

func CountByUserIDAndRoleID(t *testing.T) {
	t.Run("given correct userID and roleID, then return count", test.TestWrapper(&repoContext{}, func(t *testing.T, c *repoContext) {

	}))

	t.Run("given database error, then return error", test.TestWrapper(&repoContext{}, func(t *testing.T, c *repoContext) {
	}))
}
