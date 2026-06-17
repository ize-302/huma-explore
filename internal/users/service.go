package users

import (
	"database/sql"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ize-302/huma-explore/internal/common"
)

type UserService struct {
	Repository *UserRepository
}

func NewUserService(repo *UserRepository) *UserService {
	return &UserService{Repository: repo}
}

func ToUserResponse(user *User) UserResponse {
	return UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}
}

func (s *UserService) CreateUser(input *CreateUserRequest) (*common.SingleResponse[UserResponse], error) {
	user, err := s.Repository.CreateUserRepository(input)
	if err != nil {
		return nil, huma.Error500InternalServerError("internal server error", err)
	}
	resp := &common.SingleResponse[UserResponse]{}
	resp.Body.Data.ID = user.ID
	resp.Body.Data.Name = user.Name
	resp.Body.Data.Email = user.Email
	resp.Body.Data.CreatedAt = user.CreatedAt
	resp.Body.Message = "User successfully created"
	resp.Body.Status = true

	return resp, nil
}

func (s *UserService) FetchUsers(input *GetUsersParams) (*common.BulkResponse[[]UserResponse], error) {
	totalCount, users, err := s.Repository.FetchUsersRepository(input.Page, input.PerPage)
	if err != nil {
		return nil, huma.Error500InternalServerError("internal server error", err)
	}
	resp := &common.BulkResponse[[]UserResponse]{}
	usersList := []UserResponse{}
	for _, user := range *users {
		usersList = append(usersList, ToUserResponse(&user))
	}
	resp.Body.Data = usersList
	resp.Body.Message = "Users successfully fetched"
	resp.Body.Status = true
	perPage := input.PerPage
	page := input.Page
	resp.Body.Pagination = common.ComputePaginationMeta(totalCount, perPage, page)
	return resp, nil
}

func (s *UserService) FetchUser(id string) (*common.SingleResponse[UserResponse], error) {
	user, err := s.Repository.FetchUserRepository(id)
	switch err {
	case sql.ErrNoRows:
		return nil, huma.Error404NotFound("not found", err)
	case nil:
		resp := &common.SingleResponse[UserResponse]{}
		resp.Body.Data = ToUserResponse(user)
		resp.Body.Message = "User successfully fetched"
		resp.Body.Status = true
		return resp, nil
	default:
		panic(err)
	}
}

func (s *UserService) DeleteUser(id string) (*struct{}, error) {
	_, err := s.Repository.FetchUserRepository(id)
	switch err {
	case sql.ErrNoRows:
		return nil, huma.Error404NotFound("not found", err)
	case nil:
		return nil, s.Repository.DeleteUserRepository(id)
	default:
		panic(err)
	}
}
