package repository

import (
	"Meesho_mc/errors"
	"Meesho_mc/models"
	"sync"
)

type UserRepository struct {
	Users []*models.User
	mu    sync.RWMutex
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		Users: make([]*models.User, 0),
	}
}

func (r *UserRepository) GetUser(id int) (*models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, user := range r.Users {
		if user.Id == id {
			return user, nil
		}
	}
	return nil, errors.NewException(errors.ErrorCodeNotFound, "User not found")
}

func (r *UserRepository) FindByName(name string) (*models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, user := range r.Users {
		if user.Name == name {
			return user, nil
		}
	}
	return nil, errors.NewException(errors.ErrorCodeNotFound, "User not found")
}

func (r *UserRepository) CreateUser(name string) (*models.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	userId := len(r.Users) + 1
	newUser := models.NewUser(userId, name)
	r.Users = append(r.Users, newUser)
	return newUser, nil
}

func (r *UserRepository) UpdateUserRating(name string, rating float64) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, user := range r.Users {
		if user.Name == name {
			user.Rating = rating
			return nil
		}
	}
	return errors.NewException(errors.ErrorCodeNotFound, "User not found")
}

func (r *UserRepository) ListAllUsers() []*models.User {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.Users
}
