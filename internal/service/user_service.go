package service

import (
	"context"
	"skeleton/internal/repository"
)

type UserService interface {
	GetUserById(ctx context.Context, id int64)
	GetUserByEmail(ctx context.Context, email string)
	CreateUser(ctx context.Context, email string, name string) error
	UpdateUserById(ctx context.Context, id int64, name string) error
	DeleteUserById(ctx context.Context, id int64) error
}

type service struct {
	repository repository.UserRepository
}

func NewUserService(repository repository.UserRepository) *service {
	return &service{repository: repository}
}

func (s *service) GetUserById(ctx context.Context, id int64) {
	s.repository.GetUserByID(ctx)
}

func (s *service) GetUserByEmail(ctx context.Context, email string) {

}

func (s *service) CreateUser(ctx context.Context, email string, name string) error {
}

func (s *service) UpdateUserById(ctx context.Context, id int64, name string) error {

}

func (s *service) DeleteUserById(ctx context.Context, id int64) error {}
