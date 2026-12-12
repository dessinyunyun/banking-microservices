package iamsession_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dessinyunyun/go-common/apperror"
	"github.com/dessinyunyun/go-common/status"
	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/entity"
	"github.com/dessinyunyun/iam/pkg/module/iamsession"
)

func TestAuthorizationLoginValidatesAuthenticatesAndRotatesSession(t *testing.T) {
	repository := newMemorySessionRepository()
	repository.sessions["old-session"] = &entity.IAMBrowserSession{
		UserID:    "old-user",
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}
	authenticator := &fakeCredentialAuthenticator{userID: "authenticated-user"}
	authorization := &fakeAuthorizationFlow{redirectURL: "https://registered.example/callback?code=safe-code&state=stored-state"}
	service := iamsession.NewService(testSessionConfig(), repository, newFakeUserLookup(), authenticator, authorization)
	input := &entity.AuthorizationLoginInput{
		Identifier:               "user@example.com",
		Password:                 "secret",
		AuthorizationTransaction: "opaque-transaction",
	}

	result, err := service.LoginAuthorization(context.Background(), input, "old-session")
	if err != nil {
		t.Fatalf("authorization login: %v", err)
	}
	if !authorization.validated || authorization.completedUserID != "authenticated-user" || authorization.completedTransactionID != input.AuthorizationTransaction {
		t.Fatalf("authorization flow received unexpected values: %#v", authorization)
	}
	if !authenticator.called {
		t.Fatal("credentials were not authenticated")
	}
	if result.SessionID == "" || result.SessionID == "old-session" {
		t.Fatalf("session was not rotated: %#v", result)
	}
	if _, exists := repository.sessions["old-session"]; exists {
		t.Fatal("old session remains valid after login")
	}
	newSession := repository.sessions[result.SessionID]
	if newSession == nil || newSession.UserID != "authenticated-user" {
		t.Fatalf("new session is not bound to authenticated user: %#v", newSession)
	}
	if result.RedirectURL != authorization.redirectURL {
		t.Fatalf("redirect = %q, want server-derived %q", result.RedirectURL, authorization.redirectURL)
	}
}

func TestAuthorizationLoginCannotSelectArbitraryUserOrBypassTransactionValidation(t *testing.T) {
	validationErr := &oauthInputError{code: "invalid_request"}
	repository := newMemorySessionRepository()
	authenticator := &fakeCredentialAuthenticator{userID: "authenticated-user"}
	authorization := &fakeAuthorizationFlow{validationErr: validationErr}
	service := iamsession.NewService(testSessionConfig(), repository, newFakeUserLookup(), authenticator, authorization)

	_, err := service.LoginAuthorization(context.Background(), &entity.AuthorizationLoginInput{
		Identifier:               "attacker-selected-input-has-no-user-id",
		Password:                 "secret",
		AuthorizationTransaction: "expired-transaction",
	}, "")
	if err == nil || !errors.Is(err, validationErr) {
		t.Fatalf("validation error = %v, want preserved transaction failure", err)
	}
	if authenticator.called || authorization.completedUserID != "" || len(repository.sessions) != 0 {
		t.Fatal("invalid transaction reached authentication, completion, or session creation")
	}
}

func TestUnknownAndExpiredSessionAreInvalidAndLogoutDeletesSession(t *testing.T) {
	repository := newMemorySessionRepository()
	repository.sessions["expired"] = &entity.IAMBrowserSession{
		UserID:    "user-1",
		ExpiresAt: time.Now().UTC().Add(-time.Second),
	}
	repository.sessions["active"] = &entity.IAMBrowserSession{
		UserID:    "user-1",
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}
	users := newFakeUserLookup("user-1")
	service := iamsession.NewService(testSessionConfig(), repository, users, &fakeCredentialAuthenticator{}, &fakeAuthorizationFlow{})

	if _, valid, err := service.FindUserID(context.Background(), "missing"); err != nil || valid {
		t.Fatalf("unknown session = valid %t, error %v", valid, err)
	}
	if _, valid, err := service.FindUserID(context.Background(), "expired"); err != nil || valid {
		t.Fatalf("expired session = valid %t, error %v", valid, err)
	}
	if _, exists := repository.sessions["expired"]; exists {
		t.Fatal("expired session was not invalidated")
	}
	if err := service.Logout(context.Background(), "active"); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if _, exists := repository.sessions["active"]; exists {
		t.Fatal("logout did not delete browser session")
	}
	if err := service.Logout(context.Background(), "active"); err != nil {
		t.Fatalf("repeated logout should be idempotent: %v", err)
	}
	if err := service.Logout(context.Background(), ""); err != nil {
		t.Fatalf("logout without a session should be idempotent: %v", err)
	}
}

func TestFindUserIDReusesSessionForExistingActiveUser(t *testing.T) {
	repository := newMemorySessionRepository()
	repository.sessions["active"] = &entity.IAMBrowserSession{
		UserID:    "user-1",
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}
	users := newFakeUserLookup("user-1")
	service := iamsession.NewService(testSessionConfig(), repository, users, &fakeCredentialAuthenticator{}, &fakeAuthorizationFlow{})

	userID, valid, err := service.FindUserID(context.Background(), "active")
	if err != nil {
		t.Fatalf("find user ID: %v", err)
	}
	if !valid || userID != "user-1" {
		t.Fatalf("session resolved user %q with valid %t", userID, valid)
	}
	if _, exists := repository.sessions["active"]; !exists {
		t.Fatal("valid session was invalidated")
	}
}

func TestFindUserIDInvalidatesSessionForMissingOrDeletedUser(t *testing.T) {
	for _, name := range []string{"missing user", "deleted user"} {
		t.Run(name, func(t *testing.T) {
			repository := newMemorySessionRepository()
			repository.sessions["stale"] = &entity.IAMBrowserSession{
				UserID:    "stale-user",
				ExpiresAt: time.Now().UTC().Add(time.Hour),
			}
			users := newFakeUserLookup()
			users.errors["stale-user"] = status.New(status.NotFound, "User not found", status.Case(1))
			service := iamsession.NewService(testSessionConfig(), repository, users, &fakeCredentialAuthenticator{}, &fakeAuthorizationFlow{})

			userID, valid, err := service.FindUserID(context.Background(), "stale")
			if err != nil {
				t.Fatalf("find user ID: %v", err)
			}
			if valid || userID != "" {
				t.Fatalf("stale session resolved user %q with valid %t", userID, valid)
			}
			if _, exists := repository.sessions["stale"]; exists {
				t.Fatal("stale session remains in repository")
			}
		})
	}
}

func TestFindUserIDPreservesUserLookupFailure(t *testing.T) {
	repository := newMemorySessionRepository()
	repository.sessions["active"] = &entity.IAMBrowserSession{
		UserID:    "user-1",
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}
	databaseErr := errors.New("user database unavailable")
	users := newFakeUserLookup()
	users.errors["user-1"] = databaseErr
	service := iamsession.NewService(testSessionConfig(), repository, users, &fakeCredentialAuthenticator{}, &fakeAuthorizationFlow{})

	userID, valid, err := service.FindUserID(context.Background(), "active")
	if !errors.Is(err, databaseErr) {
		t.Fatalf("find user ID error = %v, want preserved database failure", err)
	}
	if valid || userID != "" {
		t.Fatalf("failed lookup resolved user %q with valid %t", userID, valid)
	}
	if _, exists := repository.sessions["active"]; !exists {
		t.Fatal("session was deleted after an infrastructure lookup failure")
	}
}

func TestFindUserIDPreservesStaleSessionDeletionFailure(t *testing.T) {
	repository := newMemorySessionRepository()
	repository.sessions["stale"] = &entity.IAMBrowserSession{
		UserID:    "missing-user",
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}
	deleteErr := errors.New("redis unavailable")
	repository.deleteErr = deleteErr
	users := newFakeUserLookup()
	users.errors["missing-user"] = apperror.New(apperror.EntityNotFound)
	service := iamsession.NewService(testSessionConfig(), repository, users, &fakeCredentialAuthenticator{}, &fakeAuthorizationFlow{})

	_, valid, err := service.FindUserID(context.Background(), "stale")
	if !errors.Is(err, deleteErr) {
		t.Fatalf("find user ID error = %v, want preserved Redis failure", err)
	}
	if valid {
		t.Fatal("session with failed invalidation was accepted")
	}
}

func testSessionConfig() *config.OIDC {
	return &config.OIDC{BrowserSessionTTL: 28800}
}

type memorySessionRepository struct {
	sessions  map[string]*entity.IAMBrowserSession
	deleteErr error
}

func newMemorySessionRepository() *memorySessionRepository {
	return &memorySessionRepository{sessions: make(map[string]*entity.IAMBrowserSession)}
}

func (r *memorySessionRepository) Store(_ context.Context, sessionID string, session *entity.IAMBrowserSession, _ time.Duration) error {
	r.sessions[sessionID] = session
	return nil
}

func (r *memorySessionRepository) Find(_ context.Context, sessionID string) (*entity.IAMBrowserSession, error) {
	session := r.sessions[sessionID]
	if session == nil {
		return nil, iamsession.ErrSessionNotFound
	}
	return session, nil
}

func (r *memorySessionRepository) Delete(_ context.Context, sessionID string) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}
	delete(r.sessions, sessionID)
	return nil
}

type fakeUserLookup struct {
	users  map[string]*entity.UserDto
	errors map[string]error
}

func newFakeUserLookup(userIDs ...string) *fakeUserLookup {
	lookup := &fakeUserLookup{
		users:  make(map[string]*entity.UserDto),
		errors: make(map[string]error),
	}
	for _, userID := range userIDs {
		user := new(entity.UserDto)
		user.ID = userID
		lookup.users[userID] = user
	}
	return lookup
}

func (f *fakeUserLookup) FindByID(_ context.Context, userID string) (*entity.UserDto, error) {
	if err := f.errors[userID]; err != nil {
		return nil, err
	}
	if user := f.users[userID]; user != nil {
		return user, nil
	}
	return nil, apperror.New(apperror.EntityNotFound)
}

type fakeCredentialAuthenticator struct {
	userID string
	called bool
}

func (a *fakeCredentialAuthenticator) AuthenticateCredentials(context.Context, *entity.LoginInput) (*entity.AuthenticationDto, error) {
	a.called = true
	user := new(entity.UserDto)
	user.ID = a.userID
	return &entity.AuthenticationDto{UserDto: user}, nil
}

type fakeAuthorizationFlow struct {
	validated              bool
	validationErr          error
	redirectURL            string
	completedTransactionID string
	completedUserID        string
}

func (f *fakeAuthorizationFlow) ValidateAuthorizationTransaction(context.Context, string) error {
	f.validated = true
	return f.validationErr
}

func (f *fakeAuthorizationFlow) CompleteAuthorization(_ context.Context, transactionID, userID string) (string, error) {
	f.completedTransactionID = transactionID
	f.completedUserID = userID
	return f.redirectURL, nil
}

type oauthInputError struct {
	code string
}

func (e *oauthInputError) Error() string {
	return e.code
}

func (e *oauthInputError) OAuthErrorCode() string {
	return e.code
}
