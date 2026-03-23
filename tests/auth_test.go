package tests

// import (
// 	"testing"
// 	"time"

// 	"github.com/Izumra/BotConstructor/tools/JWT"
// 	"github.com/Izumra/BotConstructor/user/tests/support"
// 	"github.com/brianvoe/gofakeit/v6"
// 	"github.com/stretchr/testify/assert"
// 	"github.com/stretchr/testify/require"
// )

// const (
// 	deltaSeconds = 1
// )

// func TestRegisterLoginHappy(t *testing.T) {
// 	ctx, suite := support.New(t)

// 	username := gofakeit.Username()
// 	password := genPass()

// 	regResp, err := suite.AuthClient.Register(ctx)
// 	require.NoError(t, err)

// 	loginResp, err := suite.AuthClient.Login(ctx, &ssov1.LoginRequest{
// 		Username: username,
// 		Password: password,
// 	})
// 	require.NoError(t, err)
// 	timeGenTokens := time.Now()

// 	//validate Token
// 	claims, err := JWT.CheckJWT(loginResp.Token, suite.Cfg.TokenSecret)
// 	require.NoError(t, err)
// 	assert.Equal(t, regResp.IdUser, claims["id_user"].(string))
// 	expectedExpTime := timeGenTokens.Add(suite.Cfg.TokenTTL).Unix()
// 	assert.InDelta(t, expectedExpTime, claims["exp"].(float64), deltaSeconds)

// 	//validate TokenOfUpdate
// 	claims, err = JWT.CheckJWT(loginResp.TokenOfUpdate, suite.Cfg.TokenSecret)
// 	require.NoError(t, err)
// 	assert.Equal(t, regResp.IdUser, claims["id_user"].(string))
// 	expectedExpTime = timeGenTokens.Add(suite.Cfg.TokenOfUdateTTL).Unix()
// 	assert.InDelta(t, expectedExpTime, claims["exp"].(float64), deltaSeconds)
// }

// func TestDoubleRegistration(t *testing.T) {
// 	ctx, suite := support.New(t)

// 	username := gofakeit.Username()
// 	password := genPass()

// 	regResp, err := suite.AuthClient.Register(ctx, &ssov1.RegisterRequest{
// 		Username: username,
// 		Password: password,
// 	})
// 	require.NoError(t, err)
// 	require.NotEmpty(t, regResp.IdUser)

// 	regResp, err = suite.AuthClient.Register(ctx, &ssov1.RegisterRequest{
// 		Username: username,
// 		Password: password,
// 	})
// 	require.ErrorContains(t, err, "Пользователь уже зарегестрирован")
// 	require.Empty(t, regResp)

// }

// func TestRegistration_FailCases(t *testing.T) {
// 	ctx, suite := support.New(t)
// 	tests := []struct {
// 		name        string
// 		username    string
// 		password    string
// 		expectedErr string
// 	}{
// 		{
// 			name:        "Test with empty username",
// 			username:    "",
// 			password:    genPass(),
// 			expectedErr: "Требуется имя пользователя",
// 		},
// 		{
// 			name:        "Test with empty password",
// 			username:    gofakeit.Username(),
// 			password:    "",
// 			expectedErr: "Требуется пароль",
// 		},
// 		{
// 			name:        "Test with empty fields",
// 			username:    "",
// 			password:    "",
// 			expectedErr: "Требуется имя пользователя",
// 		},
// 	}
// 	for _, v := range tests {
// 		t.Run(v.name, func(t *testing.T) {
// 			_, err := suite.AuthClient.Register(ctx, &ssov1.RegisterRequest{
// 				Username: v.username,
// 				Password: v.password,
// 			})
// 			require.Error(t, err)
// 			require.ErrorContains(t, err, v.expectedErr)
// 		})
// 	}
// }

// func TestLogin_FailCases(t *testing.T) {
// 	ctx, suite := support.New(t)
// 	tests := []struct {
// 		name        string
// 		username    string
// 		password    string
// 		expectedErr string
// 	}{
// 		{
// 			name:        "Test with empty username",
// 			username:    "",
// 			password:    genPass(),
// 			expectedErr: "Требуется имя пользователя",
// 		},
// 		{
// 			name:        "Test with empty password",
// 			username:    gofakeit.Username(),
// 			password:    "",
// 			expectedErr: "Требуется пароль",
// 		},
// 		{
// 			name:        "Test with empty fields",
// 			username:    "",
// 			password:    "",
// 			expectedErr: "Требуется имя пользователя",
// 		},
// 		{
// 			name:        "Test with random fields",
// 			username:    gofakeit.Username(),
// 			password:    genPass(),
// 			expectedErr: "Пользователь не найден",
// 		},
// 	}
// 	for _, v := range tests {
// 		t.Run(v.name, func(t *testing.T) {
// 			_, err := suite.AuthClient.Login(ctx, &ssov1.LoginRequest{
// 				Username: v.username,
// 				Password: v.password,
// 			})
// 			require.Error(t, err)
// 			require.ErrorContains(t, err, v.expectedErr)
// 		})
// 	}
// }

// func genPass() string {
// 	return gofakeit.Password(true, true, true, true, false, 10)
// }
