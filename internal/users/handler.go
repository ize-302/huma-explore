package users

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ize-302/huma-explore/internal/common"
)

type UserHandler struct {
	APIGroup    *huma.Group
	UserService *UserService
}

func NewUserHandler(apiGroup *huma.Group, service *UserService) *UserHandler {
	return &UserHandler{APIGroup: apiGroup, UserService: service}
}

func (h *UserHandler) RegisterRoutes() {
	userGroup := huma.NewGroup(h.APIGroup, "/users")

	huma.Register(userGroup, huma.Operation{
		OperationID:   "create-user",
		Path:          "",
		Method:        http.MethodPost,
		Summary:       "Create user",
		DefaultStatus: http.StatusCreated,
		Tags:          []string{"User"},
	}, func(ctx context.Context, input *CreateUserRequest) (*common.SingleResponse[UserResponse], error) {
		return h.UserService.CreateUser(input)
	})

	huma.Register(userGroup, huma.Operation{
		OperationID:   "get-users",
		Path:          "",
		Method:        http.MethodGet,
		Summary:       "Retrieve users",
		DefaultStatus: http.StatusOK,
		Tags:          []string{"User"},
	}, func(ctx context.Context, input *GetUsersParams) (*common.BulkResponse[[]UserResponse], error,
	) {
		return h.UserService.FetchUsers(input)
	})

	huma.Register(userGroup, huma.Operation{
		OperationID:   "get-user",
		Path:          "/{id}",
		Method:        http.MethodGet,
		Summary:       "Get a user",
		DefaultStatus: http.StatusOK,
		Tags:          []string{"User"},
	}, func(ctx context.Context, input *GetUserParams) (*common.SingleResponse[UserResponse], error,
	) {
		return h.UserService.FetchUser(input.ID)
	})

	huma.Register(userGroup, huma.Operation{
		OperationID:   "delete-user",
		Path:          "/{id}",
		Method:        http.MethodDelete,
		Summary:       "Delete user",
		DefaultStatus: http.StatusNoContent,
		Tags:          []string{"User"},
	}, func(ctx context.Context, input *DeleteUserParams) (*struct{}, error) {
		return h.UserService.DeleteUser(input.ID)
	})
}
