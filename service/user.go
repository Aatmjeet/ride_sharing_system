package service

import (
	"Meesho_mc/dto"
	"Meesho_mc/models"
	"Meesho_mc/repository"
)

type UserService struct {
	userRepository *repository.UserRepository
}

func NewUserService(userRepository *repository.UserRepository) *UserService {
	return &UserService{
		userRepository: userRepository,
	}
}

func (u *UserService) RegisterUser(request *dto.RegisterUserRequest) (*models.User, error) {
	return u.userRepository.CreateUser(request.Name)
}

func (u *UserService) FindUser(id int) (*models.User, error) {
	return u.FindUser(id)
}

func (u *UserService) FindUserByName(name string) (*models.User, error) {
	return u.FindUserByName(name)
}

func (u *UserService) ListAllUsers() []*models.User {
	return u.userRepository.ListAllUsers()
}
