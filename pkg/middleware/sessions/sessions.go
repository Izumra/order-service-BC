package sessions

import (
	"context"
	"fmt"
	"log/slog"

	userv1 "github.com/Izumra/order-service-BC/gen/user"
)

type Service struct {
	authService userv1.AuthClient
	logger      *slog.Logger
}

func New(authService userv1.AuthClient, logger *slog.Logger) *Service {
	return &Service{
		authService,
		logger,
	}
}

func (s *Service) CheckSession(ctx context.Context, session string) error {
	if session == "" {
		return fmt.Errorf("Недействительный формат сессии пользователя")
	}

	resp, err := s.authService.Session(ctx, &userv1.SessionReq{
		Session: session,
	})
	if err != nil {
		return fmt.Errorf("Не удалось получить данные о сессии пользователя")
	}

	if resp.IsRotten {
		if resp.RenewSession {
			_, err = s.authService.SessionExtend(ctx, &userv1.SessionExtendReq{
				Session: session,
			})
			if err != nil {
				return fmt.Errorf("Не удалось продлить действие сессии пользователя")
			}
		}
	} else {
		return fmt.Errorf("Срок действия сессии пользователя истек. Проведеите повторную авторизацию")
	}

	return nil
}
