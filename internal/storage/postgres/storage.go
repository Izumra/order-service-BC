package postgres

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"

	"github.com/Izumra/order-service-BC/internal/config"
)

const driver string = "postgres"

var ErrDatabaseNotAvailable = errors.New("База данных заказов не доступна")

//go:embed migrations/*.sql
var migrations embed.FS

// Rolling up available migrations
func MigrationsRoller(
	ctx context.Context,
	adminCreds config.Database,
	mainCreds config.Database,
) error {
	adminConnString := fmt.Sprintf(
		"user=%s password=%s host=%s port=%d dbname=%s sslmode=disable",
		adminCreds.User,
		adminCreds.Password,
		adminCreds.Host,
		adminCreds.Port,
		adminCreds.Database,
	)
	mainConnString := fmt.Sprintf(
		"user=%s password=%s host=%s port=%d dbname=%s sslmode=disable",
		mainCreds.User,
		mainCreds.Password,
		mainCreds.Host,
		mainCreds.Port,
		mainCreds.Database,
	)

	var db *sql.DB
	var err error

	for tries := 0; tries < 10; tries++ {
		db, err = sql.Open(driver, adminConnString)
		if err != nil {
			return fmt.Errorf(
				"Occured an error while connecting to the database for rolling up migrations. Cause: %v",
				err,
			)
		}

		if err = db.Ping(); err != nil {
			continue
		}

		break
	}
	defer db.Close()

	var dbIsExist bool
	var userIsExist bool
	db.QueryRow("SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname=$1)", mainCreds.Database).
		Scan(&dbIsExist)
	db.QueryRow("SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname=$1)", mainCreds.User).
		Scan(&userIsExist)

	if !userIsExist {
		_, err := db.Exec(
			fmt.Sprintf("CREATE USER %s WITH PASSWORD '%s'",
				mainCreds.User,
				mainCreds.Password),
		)
		if err != nil {
			return fmt.Errorf("User for '%s' db doesn't created. Cause: %v", mainCreds.User, err)
		}

	}

	if !dbIsExist {
		_, err := db.Exec(fmt.Sprintf("CREATE DATABASE %s", mainCreds.Database))
		if err != nil {
			return fmt.Errorf("Occured an error while creating the db. Cause: %v", err)
		}

		_, err = db.Exec(
			fmt.Sprintf("GRANT CONNECT ON DATABASE %s TO %s",
				mainCreds.Database,
				mainCreds.User),
		)
		if err != nil {
			return fmt.Errorf(
				"User - '%s' doesn't give an access to connect to the '%s' db. Cause: %v",
				mainCreds.User,
				mainCreds.Database,
				err,
			)
		}

		_, err = db.Exec(
			fmt.Sprintf("GRANT ALL PRIVILEGES ON DATABASE %s TO %s",
				mainCreds.Database,
				mainCreds.User),
		)
		if err != nil {
			return fmt.Errorf(
				"User - '%s' doesn't give an access to the '%s' db. Cause: %v",
				mainCreds.User,
				mainCreds.Database,
				err,
			)
		}

		adminConnString = fmt.Sprintf(
			"user=%s password=%s host=%s port=%d dbname=%s sslmode=disable",
			adminCreds.User,
			adminCreds.Password,
			adminCreds.Host,
			adminCreds.Port,
			mainCreds.Database,
		)

		db.Close()
		db, err = sql.Open(driver, adminConnString)
		if err != nil {
			return fmt.Errorf(
				"Unable to establish connection with '%s' db for user '%s'. Cause: %v",
				mainCreds.Database,
				adminCreds.User,
				err,
			)
		}

		_, err = db.Exec(
			fmt.Sprintf(
				"GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO %s",
				mainCreds.User,
			),
		)
		if err != nil {
			return err
		}

		_, err = db.Exec(
			fmt.Sprintf(
				"GRANT USAGE ON SCHEMA public to %s",
				mainCreds.User,
			),
		)
		if err != nil {
			return err
		}

		_, err = db.Exec(
			fmt.Sprintf(
				"GRANT ALL ON SCHEMA public TO %s",
				mainCreds.User,
			),
		)
		if err != nil {
			return err
		}

		_, err = db.Exec(
			fmt.Sprintf(
				"GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO %s",
				mainCreds.User,
			),
		)
		if err != nil {
			return err
		}

		_, err = db.Exec(
			fmt.Sprintf(
				"ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL PRIVILEGES ON TABLES TO %s",
				mainCreds.User,
			),
		)
		if err != nil {
			return err
		}

		_, err = db.Exec(
			fmt.Sprintf("REVOKE ALL PRIVILEGES ON DATABASE %s FROM postgres", mainCreds.Database),
		)
		if err != nil {
			return err
		}

		_, err = db.Exec("REVOKE ALL PRIVILEGES ON ALL TABLES IN SCHEMA public FROM postgres")
		if err != nil {
			return err
		}

		_, err = db.Exec(
			"ALTER DEFAULT PRIVILEGES IN SCHEMA public REVOKE ALL PRIVILEGES ON TABLES FROM postgres",
		)
		if err != nil {
			return err
		}

	}
	if err := db.Close(); err != nil {
		return err
	}

	db, err = sql.Open(driver, mainConnString)
	if err != nil {
		return fmt.Errorf(
			"Unable to establish connection with '%s' db for user '%s'. Cause: %v",
			mainCreds.Database,
			mainCreds.User,
			err,
		)
	}

	goose.SetBaseFS(migrations)

	if err = goose.SetDialect(driver); err != nil {
		panic(
			"Occured an error while setting up a dialect for rolling up migrations- " + err.Error(),
		)
	}

	if err = goose.Up(db, "migrations"); err != nil {
		panic("Occured an error while rolling up migrations - " + err.Error())
	}

	return nil
}

type Storage struct {
	addr           string
	db             *pgx.Conn
	logger         *slog.Logger
	lastFailureTry time.Time
	state          string
	mu             sync.Mutex
	conn           *pgx.Conn
	maxTries       int
	resetTimeout   time.Duration
	tries          int
}

func New(
	ctx context.Context,
	logger *slog.Logger,
	creds config.Database,
) *Storage {
	storage := new(Storage)
	storage.maxTries = 10
	storage.logger = logger
	storage.resetTimeout = time.Minute * 5

	storage.addr = fmt.Sprintf(
		"user=%s password=%s host=%s port=%d dbname=%s sslmode=disable",
		creds.User,
		creds.Password,
		creds.Host,
		creds.Port,
		creds.Database,
	)

	conn, err := pgx.Connect(ctx, storage.addr)
	if err != nil {
		logger.Error(
			"Не удалось подключиться к базе данных заказов",
			slog.Any("причина", err),
			slog.String("микросервис", "order"),
		)
		storage.state = "open"

		return storage
	}

	storage.conn = conn
	storage.state = "closed"

	return storage
}

func (s *Storage) checkConnection(ctx context.Context) (*pgx.Conn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	switch s.state {
	case "closed":
		return s.conn, nil
	case "open":
		if time.Since(s.lastFailureTry) > s.resetTimeout {
			s.state = "half-open"
		} else {
			s.logger.Info("Воронка подключения к базе данных заказов заблокирована")
			return nil, ErrDatabaseNotAvailable
		}
	}

	s.logger.Info("address for connecting to database", slog.String("address", s.addr))
	conn, err := pgx.Connect(ctx, s.addr)
	if err != nil {
		s.tries++
		s.lastFailureTry = time.Now()

		s.logger.Error(
			"Не удалось подключиться к базе данных заказов",
			slog.Any("причина", err),
			slog.String("микросервис", "order"),
		)

		if s.tries == s.maxTries {
			s.state = "open"
			s.tries = 0
		}

		return nil, ErrDatabaseNotAvailable
	}

	s.conn = conn
	s.tries = 0
	s.state = "closed"

	return conn, nil
}
