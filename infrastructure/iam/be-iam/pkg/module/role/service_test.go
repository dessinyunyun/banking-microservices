package role

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/dessinyunyun/go-common/apperror"
	gormmodel "github.com/dessinyunyun/go-common/gormx/model"
	"github.com/dessinyunyun/go-common/httpx"
	log "github.com/dessinyunyun/go-common/logging"
	"github.com/dessinyunyun/go-common/logging/zaplog"
	"github.com/dessinyunyun/go-common/pagination"
	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/dessinyunyun/iam/pkg/test"
	"github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
	"gorm.io/gorm"
)

type serviceContext struct {
	test.DefaultTestContext

	svc      Service
	mockRepo *MockRepository
	logger   log.Logger
	logs     *observer.ObservedLogs
	cfg      *config.Config
}

func (c *serviceContext) BeforeEach(t *testing.T) {
	if c.mockRepo == nil {
		c.mockRepo = &MockRepository{}
	}

	if c.logger == nil {
		core, logs := observer.New(zapcore.InfoLevel)
		c.logger = zaplog.Wrap(zap.New(core))
		c.logs = logs
	}

	if c.cfg == nil {
		c.cfg = &config.Config{}
	}

	if c.svc == nil {
		c.svc = NewService(
			c.cfg,
			c.logger,
			c.mockRepo,
		)
	}
}

var sc = &serviceContext{}

// ==========================================
// TEST FIND ALL
// ==========================================
func Test_service_FindAll(t *testing.T) {
	t.Run("Given valid filter, and no error, then return paginated data",
		test.TestWrapper(sc, func(t *testing.T, c *serviceContext) {
			filter := &entity.RoleFilterDto{}
			mockResp := &pagination.Result[entity.RoleDto]{
				Data: []entity.RoleDto{
					{Name: gofakeit.Name()},
				},
			}

			c.mockRepo.EXPECT().FindAll(c, filter).Return(mockResp, nil).Once()

			res, err := c.svc.FindAll(c, filter)
			assert.Nil(t, err)
			assert.Equal(t, mockResp, res)

			c.mockRepo.AssertExpectations(t)
		}),
	)

	t.Run("Given filter, but database return error, then return apperror.DatabaseError",
		test.TestWrapper(sc, func(t *testing.T, c *serviceContext) {
			filter := &entity.RoleFilterDto{}
			dbErr := errors.New("sql crash")

			c.mockRepo.EXPECT().FindAll(c, filter).Return(nil, dbErr).Once()

			res, err := c.svc.FindAll(c, filter)
			assertDatabaseFailure(t, err, dbErr)
			assert.Nil(t, res)

			c.mockRepo.AssertExpectations(t)
		}),
	)
}

// ==========================================
// TEST CREATE
// ==========================================
func Test_service_Create(t *testing.T) {
	t.Run("Given correct data role, when not exists, then return success created",
		test.TestWrapper(sc, func(t *testing.T, c *serviceContext) {
			fakeName := gofakeit.Name()
			roleDto := &entity.RoleDto{Name: fakeName}
			respRepo := &entity.RoleDto{
				Fields: gormmodel.Fields{ID: gofakeit.UUID()},
				Name:   fakeName,
			}

			c.mockRepo.EXPECT().FindByName(c, fakeName).Return(nil, gorm.ErrRecordNotFound).Once()
			c.mockRepo.EXPECT().Create(c, roleDto).Return(respRepo, nil).Once()

			result, err := c.svc.Create(c, roleDto)
			assert.Nil(t, err)
			assert.Equal(t, respRepo, result)

			c.mockRepo.AssertExpectations(t)
		}),
	)

	t.Run("Given data role, when FindByName hit db error, then return DatabaseError",
		test.TestWrapper(sc, func(t *testing.T, c *serviceContext) {
			fakeName := gofakeit.Name()
			roleDto := &entity.RoleDto{Name: fakeName}
			dbErr := errors.New("connection failed")

			c.mockRepo.EXPECT().FindByName(c, fakeName).Return(nil, dbErr).Once()

			result, err := c.svc.Create(c, roleDto)
			assertDatabaseFailure(t, err, dbErr)
			assert.Nil(t, result)

			c.mockRepo.AssertExpectations(t)
		}),
	)

	t.Run("Given data role, when role name already exists, then return EntityConflict error",
		test.TestWrapper(sc, func(t *testing.T, c *serviceContext) {
			fakeName := gofakeit.Name()
			roleDto := &entity.RoleDto{Name: fakeName}
			existingRole := &entity.RoleDto{Name: fakeName}

			c.mockRepo.EXPECT().FindByName(c, fakeName).Return(existingRole, nil).Once()

			result, err := c.svc.Create(c, roleDto)
			assert.Error(t, err)
			assert.Equal(t, "40901001", httpx.NewError(err).Code)
			assert.Nil(t, errors.Unwrap(err))
			appError, ok := apperror.As(err)
			if assert.True(t, ok) {
				assert.Equal(t, "Role already exists", appError.PublicMessage())
			}
			assert.Nil(t, result)

			c.mockRepo.AssertExpectations(t)
		}),
	)

	t.Run("Given correct data role, when Create hit db error, then return DatabaseError",
		test.TestWrapper(sc, func(t *testing.T, c *serviceContext) {
			fakeName := gofakeit.Name()
			roleDto := &entity.RoleDto{Name: fakeName}
			dbErr := errors.New("insert broken")

			c.mockRepo.EXPECT().FindByName(c, fakeName).Return(nil, gorm.ErrRecordNotFound).Once()
			c.mockRepo.EXPECT().Create(c, roleDto).Return(nil, dbErr).Once()

			result, err := c.svc.Create(c, roleDto)
			assertDatabaseFailure(t, err, dbErr)
			assert.Nil(t, result)

			c.mockRepo.AssertExpectations(t)
		}),
	)
}

// ==========================================
// TEST DELETE
// ==========================================
func Test_service_Delete(t *testing.T) {
	t.Run("Given valid ID without user assigned, then delete successfully",
		test.TestWrapper(sc, func(t *testing.T, c *serviceContext) {
			targetID := gofakeit.UUID()

			c.mockRepo.EXPECT().ValidateRoleWithoutUser(c, targetID).Return(COUNT_EMPTY, nil).Once()
			c.mockRepo.EXPECT().Delete(c, targetID).Return(nil).Once()

			err := c.svc.Delete(c, targetID)
			assert.Nil(t, err)

			c.mockRepo.AssertExpectations(t)
		}),
	)

	t.Run("Given ID, when ValidateRoleWithoutUser hit db error, then return DatabaseError",
		test.TestWrapper(sc, func(t *testing.T, c *serviceContext) {
			targetID := gofakeit.UUID()
			dbErr := errors.New("query validation error")

			c.mockRepo.EXPECT().ValidateRoleWithoutUser(c, targetID).Return(COUNT_EMPTY, dbErr).Once()

			err := c.svc.Delete(c, targetID)
			assertDatabaseFailure(t, err, dbErr)

			c.mockRepo.AssertExpectations(t)
		}),
	)

	t.Run("Given ID, when role is still assigned to active user, then return BadRequest error",
		test.TestWrapper(sc, func(t *testing.T, c *serviceContext) {
			targetID := gofakeit.UUID()
			var activeUserCount int64
			activeUserCount = 3

			c.mockRepo.EXPECT().ValidateRoleWithoutUser(c, targetID).Return(activeUserCount, nil).Once()

			err := c.svc.Delete(c, targetID)
			assert.Error(t, err)

			c.mockRepo.AssertExpectations(t)
		}),
	)

	t.Run("Given ID, when Delete command hit db error, then return DatabaseError",
		test.TestWrapper(sc, func(t *testing.T, c *serviceContext) {
			targetID := gofakeit.UUID()
			dbErr := errors.New("foreign key violation/failed delete")

			c.mockRepo.EXPECT().ValidateRoleWithoutUser(c, targetID).Return(COUNT_EMPTY, nil).Once()
			c.mockRepo.EXPECT().Delete(c, targetID).Return(dbErr).Once()

			err := c.svc.Delete(c, targetID)
			assertDatabaseFailure(t, err, dbErr)

			c.mockRepo.AssertExpectations(t)
		}),
	)
}

func assertDatabaseFailure(t *testing.T, err error, cause error) {
	t.Helper()
	assert.ErrorIs(t, err, apperror.DatabaseError)
	assert.ErrorIs(t, err, cause)

	appError, ok := apperror.As(err)
	if !assert.True(t, ok) {
		return
	}
	assert.Equal(t, apperror.DatabaseError.Kind(), appError.Kind())
	assert.Equal(t, apperror.DatabaseError.CaseCode(), appError.CaseCode())
	assert.Equal(t, apperror.DatabaseError.PublicMessage(), appError.PublicMessage())
}

type persistenceStub struct {
	Repository
	cause error
}

func (r persistenceStub) FindByID(context.Context, string) (*entity.RoleDto, error) {
	return nil, r.cause
}
func (r persistenceStub) FindByName(context.Context, string) (*entity.RoleDto, error) {
	return nil, gorm.ErrRecordNotFound
}
func (r persistenceStub) Create(context.Context, *entity.RoleDto) (*entity.RoleDto, error) {
	return nil, r.cause
}
func TestServicePersistenceErrors(t *testing.T) {
	for _, tc := range []struct {
		name          string
		cause         error
		write         bool
		code, message string
	}{
		{"missing", gorm.ErrRecordNotFound, false, "40401001", "Role not found"},
		{"lookup database", errors.New("PRIVATE SQL"), false, "50001001", "Error in database operation"},
		{"duplicate", &mysql.MySQLError{Number: 1062, Message: "PRIVATE for key 'unique_key'"}, true, "40901001", "Role already exists"},
		{"write database", errors.New("PRIVATE SQL"), true, "50001001", "Error in database operation"},
		{"canceled", context.Canceled, false, "49901000", "request canceled"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cause := fmt.Errorf("PRIVATE wrapped: %w", tc.cause)
			svc := NewService(nil, zaplog.Wrap(nil), persistenceStub{cause: cause})
			var err error
			if tc.write {
				_, err = svc.Create(context.Background(), &entity.RoleDto{})
			} else {
				_, err = svc.FindByID(context.Background(), "id")
			}
			public := httpx.NewError(err)
			if public.Code != tc.code || public.Message != tc.message {
				t.Fatalf("response: %#v", public)
			}
			if !errors.Is(err, tc.cause) {
				t.Fatalf("cause lost: %v", err)
			}
			var driverCause *mysql.MySQLError
			if tc.name == "duplicate" && !errors.As(err, &driverCause) {
				t.Fatal("driver cause lost")
			}
			body, _ := json.Marshal(public)
			if strings.Contains(string(body), "PRIVATE") {
				t.Fatalf("cause leaked: %s", body)
			}
		})
	}
}
