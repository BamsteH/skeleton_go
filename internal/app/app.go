package app

import (
	"context"
	"github.com/rabbitmq/amqp091-go"
	"skeleton/internal/config"
	"skeleton/internal/database"
	"skeleton/internal/rabbitmq"
	"skeleton/internal/repository"
	"skeleton/internal/service"
)

type App struct {
	Config      *config.Config
	DB          database.Database
	RabbitMQ    *amqp091.Connection
	UserRepo    *repository.UserRepository
	UserService *service.UserService
	Consumer    *rabbitmq.Consumer
	Publisher   *rabbitmq.Publisher
}

func NewApp(cfg *config.Config) (*App, error) {
	db, err := database.New(database.Config{DSN: cfg.Database.DSN})
	if err != nil {
		return nil, err
	}

	rabbitConn, err := rabbitmq.NewConnection(cfg.RabbitMQ, cfg.TLS)
	if err != nil {
		return nil, err
	}

	userRepo := repository.NewUserRepository(db)
	eventService := service.NewEventService(userRepo)
	consumer := rabbitmq.NewConsumer(rabbitConn, eventService)
	publisher := rabbitmq.NewPublisher(rabbitConn)

	return &App{
		Config:       cfg,
		DB:           db,
		RabbitMQ:     rabbitConn,
		UserRepo:     userRepo,
		EventService: eventService,
		Consumer:     consumer,
		Publisher:    publisher,
	}, nil
}

func (app *App) Start(ctx context.Context) error {

	return nil
}

func (a *App) Shutdown() {
	a.RabbitMQ.Close()
	a.DB.Close()
}
