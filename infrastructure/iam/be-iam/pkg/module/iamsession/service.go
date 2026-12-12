package iamsession

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"

	"github.com/dessinyunyun/go-common/apperror"
	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/entity"
)

type CredentialAuthenticator interface {
	AuthenticateCredentials(ctx context.Context, request *entity.LoginInput) (*entity.AuthenticationDto, error)
}

type AuthorizationFlow interface {
	ValidateAuthorizationTransaction(ctx context.Context, transactionID string) error
	CompleteAuthorization(ctx context.Context, transactionID, userID string) (string, error)
}

type UserLookup interface {
	FindByID(ctx context.Context, id string) (*entity.UserDto, error)
}

type Service interface {
	FindUserID(ctx context.Context, sessionID string) (string, bool, error)
	LoginAuthorization(ctx context.Context, input *entity.AuthorizationLoginInput, currentSessionID string) (*entity.AuthorizationLoginResult, error)
	Logout(ctx context.Context, sessionID string) error
}

type service struct {
	config        *config.OIDC
	repository    Repository
	users         UserLookup
	authenticator CredentialAuthenticator
	authorization AuthorizationFlow
	now           func() time.Time
}

func NewService(configuration *config.OIDC, repository Repository, users UserLookup, authenticator CredentialAuthenticator, authorization AuthorizationFlow) Service {
	return &service{
		config:        configuration,
		repository:    repository,
		users:         users,
		authenticator: authenticator,
		authorization: authorization,
		now:           func() time.Time { return time.Now().UTC() },
	}
}

func (s *service) FindUserID(ctx context.Context, sessionID string) (string, bool, error) {
	if sessionID == "" {
		return "", false, nil
	}
	session, err := s.repository.Find(ctx, sessionID)
	if err != nil {
		if errors.Is(err, ErrSessionNotFound) {
			return "", false, nil
		}
		return "", false, err
	}
	if session == nil || session.UserID == "" || !session.ExpiresAt.After(s.now()) {
		return s.invalidate(ctx, sessionID)
	}

	user, err := s.users.FindByID(ctx, session.UserID)
	if err != nil {
		if appErr, ok := apperror.As(err); ok && appErr.Kind() == apperror.KindNotFound && appErr.CaseCode() == 1 {
			return s.invalidate(ctx, sessionID)
		}
		return "", false, err
	}
	if user == nil || user.ID == "" {
		return s.invalidate(ctx, sessionID)
	}
	return session.UserID, true, nil
}

func (s *service) invalidate(ctx context.Context, sessionID string) (string, bool, error) {
	if err := s.repository.Delete(ctx, sessionID); err != nil {
		return "", false, err
	}
	return "", false, nil
}

func (s *service) LoginAuthorization(ctx context.Context, input *entity.AuthorizationLoginInput, currentSessionID string) (*entity.AuthorizationLoginResult, error) {
	if input == nil {
		return nil, apperror.New(apperror.BadRequest, apperror.WithPublicMessage("authorization login is required"))
	}
	if err := s.authorization.ValidateAuthorizationTransaction(ctx, input.AuthorizationTransaction); err != nil {
		return nil, authorizationInputError(err)
	}
	authenticated, err := s.authenticator.AuthenticateCredentials(ctx, &entity.LoginInput{
		Identifier: input.Identifier,
		Password:   input.Password,
		IPAddress:  input.IPAddress,
		UserAgent:  input.UserAgent,
	})
	if err != nil {
		return nil, err
	}
	if authenticated == nil || authenticated.UserDto == nil || authenticated.UserDto.ID == "" {
		return nil, apperror.InternalServerError
	}

	sessionID, session, err := s.rotate(ctx, currentSessionID, authenticated.UserDto.ID)
	if err != nil {
		return nil, err
	}
	redirectURL, err := s.authorization.CompleteAuthorization(ctx, input.AuthorizationTransaction, authenticated.UserDto.ID)
	if err != nil {
		_ = s.repository.Delete(ctx, sessionID)
		return nil, authorizationInputError(err)
	}
	return &entity.AuthorizationLoginResult{
		RedirectURL: redirectURL,
		SessionID:   sessionID,
		ExpiresAt:   session.ExpiresAt,
	}, nil
}

func (s *service) Logout(ctx context.Context, sessionID string) error {
	return s.repository.Delete(ctx, sessionID)
}

func (s *service) rotate(ctx context.Context, currentSessionID, userID string) (string, *entity.IAMBrowserSession, error) {
	sessionID, err := randomSessionID()
	if err != nil {
		return "", nil, err
	}
	now := s.now()
	session := &entity.IAMBrowserSession{
		UserID:    userID,
		CreatedAt: now,
		ExpiresAt: now.Add(time.Duration(s.config.BrowserSessionTTL) * time.Second),
	}
	if err := s.repository.Store(ctx, sessionID, session, time.Duration(s.config.BrowserSessionTTL)*time.Second); err != nil {
		return "", nil, err
	}
	if err := s.repository.Delete(ctx, currentSessionID); err != nil {
		_ = s.repository.Delete(ctx, sessionID)
		return "", nil, err
	}
	return sessionID, session, nil
}

func randomSessionID() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

func authorizationInputError(err error) error {
	var protocolErr interface{ OAuthErrorCode() string }
	if errors.As(err, &protocolErr) && protocolErr.OAuthErrorCode() != "server_error" {
		return apperror.Wrap(
			apperror.BadRequest,
			err,
			apperror.WithPublicMessage("authorization transaction is invalid or expired"),
		)
	}
	return err
}
