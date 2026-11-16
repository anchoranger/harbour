package services

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"html/template"
	"math/big"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/anchoranger/harbour/internal/infrastructure/email"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	authv1 "github.com/anchoranger/harbour/gen/harbour/auth/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func generateSixDigitCode() (string, error) {
	code, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", code), nil
}

func (s *AuthService) SendSmsCode(ctx context.Context, tenantId int64, phoneNumber string) error {
	_, err := s.pool.WithTenantSchema(ctx, tenantId, func(ctx context.Context, tx pgx.Tx) (*models.User, error) {
		queries := models.New(tx)

		user, err := queries.GetUserByPhoneNumber(ctx, &phoneNumber)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, nil
			}
			return nil, err
		}

		code, err := generateSixDigitCode()
		if err != nil {
			return nil, err
		}

		_, err = queries.CreateOneTimeCode(ctx, &models.CreateOneTimeCodeParams{Code: code, UserID: user.ID, ExpireAt: time.Now().Add(15 * time.Minute)})
		if err != nil {
			return nil, err
		}

		// TODO: Send SMS

		return user, nil
	})
	return err
}

type OneTimeCodeEmailContext struct {
	Username     string
	Code         string
	ValidMinutes uint32
}

func (s *AuthService) SendEmailCode(ctx context.Context, tenantId int64, emailAddress string) error {
	_, err := s.pool.WithTenantSchema(ctx, tenantId, func(ctx context.Context, tx pgx.Tx) (*models.User, error) {
		queries := models.New(tx)

		user, err := queries.GetUserByEmail(ctx, &emailAddress)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, nil
			}
			return nil, err
		}

		code, err := generateSixDigitCode()
		if err != nil {
			return nil, err
		}

		_, err = queries.CreateOneTimeCode(ctx, &models.CreateOneTimeCodeParams{Code: code, UserID: user.ID, ExpireAt: time.Now().Add(15 * time.Minute)})
		if err != nil {
			return nil, err
		}

		tmplFile := "template/one_time_code.html.tmpl"
		tmpl, err := template.New(tmplFile).ParseFiles(tmplFile)
		if err != nil {
			return nil, err
		}

		var output bytes.Buffer
		if err := tmpl.Execute(&output, OneTimeCodeEmailContext{user.Username, code, 15}); err != nil {
			return nil, err
		}

		recipients := []email.Address{{Name: user.Username, Email: emailAddress}}
		subject := fmt.Sprintf("Your one time code is %s", code)
		if err := s.email.SendMail(recipients, subject, "text/html", output.String()); err != nil {
			return nil, err
		}

		return user, nil
	})
	return err
}

func (s *AuthService) GetTwoFactorMethods(ctx context.Context, tenantId, userID int64) (*authv1.GetTwoFactorResponse, error) {
	authMethods, err := s.pool.WithTenantSchema(ctx, tenantId, func(ctx context.Context, tx pgx.Tx) (*models.GetUserTwoFactorAuthenticationMethodsRow, error) {
		queries := models.New(tx)

		return queries.GetUserTwoFactorAuthenticationMethods(ctx, userID)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &authv1.GetTwoFactorResponse{}, nil
		}
		return nil, err
	}

	var (
		smsInfo   []*typesv1.SmsTwoFactorInfo
		emailInfo []*typesv1.EmailTwoFactorInfo
	)

	if phoneNumber := authMethods.User.PhoneNumber; authMethods.SmsCode > 0 && phoneNumber != nil {
		smsInfo = append(smsInfo, &typesv1.SmsTwoFactorInfo{PhoneNumber: *phoneNumber})
	}

	if email := authMethods.User.Email; authMethods.SmsCode > 0 && email != nil {
		emailInfo = append(emailInfo, &typesv1.EmailTwoFactorInfo{Email: *email})
	}

	return &authv1.GetTwoFactorResponse{
		Sms:              smsInfo,
		Email:            emailInfo,
		AuthenticatorApp: authMethods.AuthenticatorApp > 0,
		SingleUseCode:    authMethods.BackupCode > 0,
	}, nil
}
