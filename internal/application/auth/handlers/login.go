package handlers

import (
	"context"
	"errors"

	authv1 "github.com/anchoranger/harbour/gen/harbour/auth/v1"
	"github.com/anchoranger/harbour/internal/application/auth/services"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
)

// Login accepts user credentials to generate a JWT access and refresh token.
// Can be used without authentication.
//
// Already signed in account is advised to use Refresh to generate access token instead, as
// this will not invalidate old refresh tokens.
// A viable fix would be to login and logout when successfully logged to in invalidate the old
// tokens.
func (s *AuthHandler) Login(ctx context.Context, req *authv1.LoginRequest) (*authv1.LoginResponse, error) {
	userClaims, err := s.service.AuthenticateWithUsernamePassword(ctx, req.TenantId, req.Username, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrAuthenticationFailed) {
			return nil, common.ErrUnauthenticated
		}

		return nil, common.ErrInternal
	}

	access, refresh, err := s.authManager.Generate(ctx, *userClaims)
	if err != nil {
		return nil, common.ErrInternal
	}

	if userClaims.AuthenticationState == auth.AuthenticationStateTwoFactor {
		return &authv1.LoginResponse{
			AccessToken:  access.GetToken(),
			RefreshToken: refresh.GetToken(),
			TwoFactor:    true,
		}, nil
	}

	return &authv1.LoginResponse{
		AccessToken:  access.GetToken(),
		RefreshToken: refresh.GetToken(),
		TwoFactor:    false,
	}, nil
}
