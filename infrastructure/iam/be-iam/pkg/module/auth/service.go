package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"time"

	"github.com/dessinyunyun/go-common/apperror"
	"github.com/dessinyunyun/go-common/gormx/dberror"
	mylog "github.com/dessinyunyun/go-common/logging"
	"github.com/dessinyunyun/go-common/status"
	"github.com/dessinyunyun/iam/config"
	"github.com/dessinyunyun/iam/pkg/entity"
	rolehaspermission "github.com/dessinyunyun/iam/pkg/module/role/role_has_permission"
	userModule "github.com/dessinyunyun/iam/pkg/module/user"
	userhasrole "github.com/dessinyunyun/iam/pkg/module/user/user_has_role"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	Register(ctx context.Context, request *entity.RegisterInput) (*entity.AuthenticationDto, error)
	Login(ctx context.Context, request *entity.LoginInput) (*entity.AuthenticationDto, error)
	Logout(ctx context.Context, request *entity.LogoutInput) error
	RefreshToken(ctx context.Context, refreshToken string) (*entity.AuthenticationDto, error)
	VerifyAccessToken(accessToken string, config *config.Config) (*entity.CustomClaims, error)
	VerifyRefreshToken(refreshToken string, config *config.Config) (*entity.CustomClaims, error)
}

type CredentialService interface {
	Service
	AuthenticateCredentials(ctx context.Context, request *entity.LoginInput) (*entity.AuthenticationDto, error)
}

type service struct {
	cfg                      *config.Config
	logger                   mylog.Logger
	userService              userModule.Service
	userhasroleService       userhasrole.Service
	roleHasPermissionService rolehaspermission.Service
	repo                     Repository
}

func NewService(
	cfg *config.Config,
	logger mylog.Logger,
	userService userModule.Service,
	userhasroleService userhasrole.Service,
	roleHasPermissionService rolehaspermission.Service,
	repo Repository,
) CredentialService {
	return &service{
		cfg:                      cfg,
		userService:              userService,
		userhasroleService:       userhasroleService,
		roleHasPermissionService: roleHasPermissionService,
		repo:                     repo,
		logger:                   logger,
	}
}

func (s *service) Register(ctx context.Context, request *entity.RegisterInput) (*entity.AuthenticationDto, error) {

	hashPassword, err := hashPassword(request.Password)
	if err != nil {
		s.logger.LogError(
			ctx,
			err,
			"error hashPassword",
		)
		return nil, apperror.InternalServerError
	}

	request.Password = hashPassword

	createUser, err := s.userService.Create(ctx, request.InputRegisterToDtoUser())
	if err != nil {
		return nil, err
	}

	return &entity.AuthenticationDto{
		UserDto: createUser,
	}, nil
}

func (s *service) Login(ctx context.Context, request *entity.LoginInput) (*entity.AuthenticationDto, error) {
	authenticated, err := s.AuthenticateCredentials(ctx, request)
	if err != nil {
		return nil, err
	}
	user := authenticated.UserDto
	roleIDs := make([]string, 0, len(authenticated.UserHasRoleDto))
	for _, userRole := range authenticated.UserHasRoleDto {
		roleIDs = append(roleIDs, userRole.Role.ID)
	}

	accessToken, accessClaims, err := GenerateAccessToken(user, roleIDs, s.cfg)
	if err != nil {
		s.logger.LogError(ctx, err, "error generating access token")
		return nil, apperror.InternalServerError
	}

	refreshToken, refreshClaims, err := GenerateRefreshToken(user, s.cfg)
	if err != nil {
		s.logger.LogError(ctx, err, "error generating refresh token")
		return nil, apperror.InternalServerError
	}

	err = s.InsertRefreshToken(ctx, &entity.AuthenticationDto{
		UserDto:      user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		IPAddress:    request.IPAddress,
		UserAgent:    request.UserAgent,
		// The persisted record belongs to the refresh token, so its database
		// expiry must follow the refresh-token claims rather than the access token.
		ExpiredAt: refreshClaims.ExpiresAt.Time,
	})
	if err != nil {
		return nil, err
	}

	authenticated.AccessToken = accessToken
	authenticated.RefreshToken = refreshToken
	authenticated.TokenType = "Bearer"
	authenticated.ExpiredAt = accessClaims.ExpiresAt.Time
	return authenticated, nil
}

func (s *service) AuthenticateCredentials(ctx context.Context, request *entity.LoginInput) (*entity.AuthenticationDto, error) {
	user, err := s.userService.FindByUsername(ctx, request.Identifier)
	if err != nil {
		return nil, err
	}

	if !checkPasswordHash(request.Password, user.Password) {
		return nil, apperror.InvalidCredential
	}

	userRoles, err := s.userhasroleService.FindAllByUserID(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	userRoles = uniqueUserRoles(userRoles)
	roleIDs := make([]string, 0, len(userRoles))
	for _, userRole := range userRoles {
		roleIDs = append(roleIDs, userRole.Role.ID)
	}

	permissionRoles, err := s.roleHasPermissionService.FindAllByRoleIDs(ctx, roleIDs)
	if err != nil {
		return nil, err
	}
	permissionRoles = uniquePermissionRoles(permissionRoles)

	return &entity.AuthenticationDto{
		UserDto:         user,
		UserHasRoleDto:  userRoles,
		PermissionRoles: permissionRoles,
	}, nil
}

func uniqueUserRoles(relations []entity.UserHasRoleDto) []entity.UserHasRoleDto {
	seen := make(map[string]struct{}, len(relations))
	unique := make([]entity.UserHasRoleDto, 0, len(relations))
	for _, relation := range relations {
		key := relation.Role.ID
		if key == "" {
			key = relation.RoleID
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		unique = append(unique, relation)
	}
	sort.SliceStable(unique, func(left, right int) bool {
		if unique[left].Role.Name == unique[right].Role.Name {
			return unique[left].RoleID < unique[right].RoleID
		}
		return unique[left].Role.Name < unique[right].Role.Name
	})
	return unique
}

func uniquePermissionRoles(relations []entity.RoleHasPermissionDto) []entity.RoleHasPermissionDto {
	seen := make(map[string]struct{}, len(relations))
	unique := make([]entity.RoleHasPermissionDto, 0, len(relations))
	for _, relation := range relations {
		key := relation.Permission.ID
		if key == "" {
			key = relation.PermissionID
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		unique = append(unique, relation)
	}
	sort.SliceStable(unique, func(left, right int) bool {
		if unique[left].Permission.Name == unique[right].Permission.Name {
			return unique[left].PermissionID < unique[right].PermissionID
		}
		return unique[left].Permission.Name < unique[right].Permission.Name
	})
	return unique
}

func (s *service) Logout(ctx context.Context, request *entity.LogoutInput) error {
	hashRefreshToken := hashToken(request.RefreshToken)
	err := s.repo.RevokeRefreshToken(ctx, hashRefreshToken)
	if err != nil {
		s.logger.LogError(ctx, err, "error revoking refresh token")
		return status.Database(err)
	}
	return nil
}

func (s *service) InsertRefreshToken(ctx context.Context, authDto *entity.AuthenticationDto) error {
	hashRefreshToken := hashToken(authDto.RefreshToken)
	authDto.RefreshToken = hashRefreshToken
	err := s.repo.CreateRefreshToken(ctx, authDto)
	if err != nil {
		s.logger.LogError(ctx, err, "error creating refresh token")
		return status.Database(err)
	}
	return nil
}

func (s *service) RefreshToken(ctx context.Context, refreshToken string) (*entity.AuthenticationDto, error) {
	res, err := s.repo.FindRefreshTokenByHashToken(ctx, hashToken(refreshToken))
	if err != nil {
		if dberror.IsNotFound(err) {
			return nil, apperror.Wrap(apperror.InvalidToken, err)
		}
		s.logger.LogError(ctx, err, "error finding refresh token")
		return nil, status.Database(err)
	}

	if res.IsRevoked {
		return nil, apperror.InvalidToken
	}

	if res.ExpiredAt.Before(time.Now()) {
		return nil, apperror.InvalidToken
	}

	claims, err := s.VerifyRefreshToken(refreshToken, s.cfg)
	if err != nil {
		s.logger.LogError(ctx, err, "error verifying refresh token")
		return nil, apperror.InvalidToken
	}

	user, err := s.userService.FindByID(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}

	userRoles, err := s.userhasroleService.FindAllByUserID(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	var roleIds []string
	for _, userRole := range uniqueUserRoles(userRoles) {
		roleIds = append(roleIds, userRole.Role.ID)
	}

	accesToken, accessClaims, err := GenerateAccessToken(user, roleIds, s.cfg)
	if err != nil {
		s.logger.LogError(ctx, err, "error generating access token")
		return nil, apperror.InternalServerError
	}

	return &entity.AuthenticationDto{
		AccessToken:  accesToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiredAt:    accessClaims.ExpiresAt.Time,
	}, nil
}

func GenerateAccessToken(user *entity.UserDto, roleIds []string, config *config.Config) (string, entity.CustomClaims, error) {
	claims := entity.CustomClaims{
		UserID:  user.ID,
		RoleIDs: roleIds,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(config.Auth.AccessTokenExpire) * time.Second)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        uuid.New().String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	accessToken, err := token.SignedString([]byte(config.Auth.SecretKey))
	if err != nil {
		return "", entity.CustomClaims{}, err
	}

	return accessToken, claims, nil
}

func GenerateRefreshToken(user *entity.UserDto, config *config.Config) (string, entity.CustomClaims, error) {
	claims := entity.CustomClaims{
		UserID: user.ID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(config.Auth.RefreshTokenExpire) * time.Second)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        uuid.New().String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	refreshToken, err := token.SignedString([]byte(config.Auth.RefreshSecretKey))
	if err != nil {
		return "", entity.CustomClaims{}, err
	}

	return refreshToken, claims, nil
}

func (s *service) VerifyAccessToken(accessToken string, config *config.Config) (*entity.CustomClaims, error) {
	token, err := jwt.ParseWithClaims(accessToken, &entity.CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(config.Auth.SecretKey), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*entity.CustomClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, apperror.InvalidToken
}

func (s *service) VerifyRefreshToken(refreshToken string, config *config.Config) (*entity.CustomClaims, error) {
	token, err := jwt.ParseWithClaims(refreshToken, &entity.CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		// Gunakan RefreshSecretKey
		return []byte(config.Auth.RefreshSecretKey), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*entity.CustomClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, apperror.InvalidToken
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
