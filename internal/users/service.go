package users

import (
	"context"
	"log"
	"net/mail"
	"strings"

	"github.com/krunalchavhan26/go-graphqlserver-mongodb/internal/apperr"
)

type UserService interface {
	Create(ctx context.Context, name string, email string) (*User, error)
	GetByID(ctx context.Context, id string) (*User, error)
	GetAll(ctx context.Context) ([]*User, error)
	Update(ctx context.Context, id string, input *UpdateUserInput) (*User, error)
	Delete(ctx context.Context, id string) error
}

type DefaultUserService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *DefaultUserService {
	return &DefaultUserService{
		repo: repo,
	}
}

func (s *DefaultUserService) Create(ctx context.Context, name string, email string) (*User, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, apperr.Invalid("name is required")
	}
	if err := validateEmail(email); err != nil {
		return nil, err
	}

	user, err := s.repo.Create(ctx, &User{Name: name, Email: strings.TrimSpace(email)})
	if err != nil {
		log.Printf("user.service.create: %v", err)
		return nil, err
	}

	return user, nil
}

func (s *DefaultUserService) GetByID(ctx context.Context, id string) (*User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		log.Printf("user.service.getbyid: %v", err)
		return nil, apperr.NotFound(err)
	}
	if user == nil {
		return nil, apperr.ErrNotFound
	}

	return user, nil
}

func (s *DefaultUserService) GetAll(ctx context.Context) ([]*User, error) {
	users, err := s.repo.GetAll(ctx)
	if err != nil {
		log.Printf("user.service.getall: %v", err)
		return nil, err
	}
	if users == nil {
		users = []*User{}
	}

	return users, nil
}

func (s *DefaultUserService) Update(ctx context.Context, id string, input *UpdateUserInput) (*User, error) {
	if input == nil || (input.Name == nil && input.Email == nil) {
		return nil, apperr.Invalid("nothing to update")
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, apperr.Invalid("name cannot be empty")
		}
		input.Name = &name
	}

	if input.Email != nil {
		email := strings.TrimSpace(*input.Email)
		if err := validateEmail(email); err != nil {
			return nil, err
		}
		input.Email = &email
	}

	user, err := s.repo.Update(ctx, id, input)
	if err != nil {
		log.Printf("user.service.update: %v", err)
		return nil, apperr.NotFound(err)
	}

	return user, nil
}

func (s *DefaultUserService) Delete(ctx context.Context, id string) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		log.Printf("user.service.delete: %v", err)
		return apperr.NotFound(err)
	}

	return nil
}

func validateEmail(email string) error {
	email = strings.TrimSpace(email)

	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return apperr.Invalid("email is not valid")
	}

	return nil
}
