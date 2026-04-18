package grpcauth

import (
	"authService/api/gen/v1"
	"authService/internal/domain/models"
	"authService/internal/services/auth"
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type authMock struct {
	mock.Mock
}

func (m *authMock) Login(ctx context.Context, user models.User, appId int) (string, error) {
	args := m.Called(ctx, user, appId)
	return args.String(0), args.Error(1)
}

func (m *authMock) IsAdmin(ctx context.Context, telegramID int64) (bool, error) {
	args := m.Called(ctx, telegramID)
	return args.Bool(0), args.Error(1)
}

func TestServerAPI_Login_Validation_AppIDRequired(t *testing.T) {
	t.Parallel()

	srv := &serverAPI{auth: &authMock{}}

	_, err := srv.Login(context.Background(), &v1.LoginRequest{
		TelegramId: 1,
		AppId:      0,
	})
	require.Error(t, err)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.InvalidArgument, st.Code())
	assert.Equal(t, "app_id is required", st.Message())
}

func TestServerAPI_Login_Validation_TelegramIDInvalid(t *testing.T) {
	t.Parallel()

	srv := &serverAPI{auth: &authMock{}}

	_, err := srv.Login(context.Background(), &v1.LoginRequest{
		TelegramId: 0,
		AppId:      1,
	})
	require.Error(t, err)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.InvalidArgument, st.Code())
	assert.Equal(t, "telegram_id is invalid", st.Message())
}

func TestServerAPI_Login_PassesMappedUser_MapsToken_AndCastsAppID(t *testing.T) {
	t.Parallel()

	const (
		telegramID = int64(42)
		username   = "some_username"
		firstName  = "Some"
		lastName   = "User"
		token      = "test-token"
	)
	const appID int64 = 777

	m := &authMock{}
	m.On(
		"Login",
		mock.Anything,
		mock.MatchedBy(func(u models.User) bool {
			return u.Telegram_id == telegramID &&
				u.Username == username &&
				u.First_name == firstName &&
				u.Last_name == lastName
		}),
		int(appID),
	).Return(token, nil).Once()

	srv := &serverAPI{auth: m}

	resp, err := srv.Login(context.Background(), &v1.LoginRequest{
		TelegramId: telegramID,
		Username:   username,
		FirstName:  firstName,
		LastName:   lastName,
		AppId:      appID,
	})
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, token, resp.GetToken())

	m.AssertExpectations(t)
}

func TestServerAPI_Login_InvalidCredentials_ReturnsInvalidArgument(t *testing.T) {
	t.Parallel()

	m := &authMock{}
	m.On("Login", mock.Anything, mock.Anything, mock.Anything).
		Return("", fmt.Errorf("wrapped: %w", auth.ErrInvalidCredentials)).
		Once()

	srv := &serverAPI{auth: m}

	_, err := srv.Login(context.Background(), &v1.LoginRequest{
		TelegramId: 1,
		AppId:      1,
	})
	require.Error(t, err)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.InvalidArgument, st.Code())
	assert.Equal(t, "invalid credentials", st.Message())

	m.AssertExpectations(t)
}

