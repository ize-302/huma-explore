// Package users
package users

import "time"

type UserResponse struct {
	ID        int       `json:"id" doc:"User's ID" validate:"required" example:"1"`
	Name      string    `json:"name" doc:"User's name" maxLength:"50" example:"Adavize Hassan"`
	Email     string    `json:"email" doc:"User's valid email address" example:"user@example.com"`
	CreatedAt time.Time `json:"created_at" validate:"required"`
}

type CreateUserRequest struct {
	Body *struct {
		Name  string `json:"name" doc:"User's name" maxLength:"50" example:"Adavize Hassan"`
		Email string `json:"email" format:"email"  doc:"User's valid email address" example:"user@example.com"`
	}
}

type DeleteUserParams struct {
	ID string `path:"id" doc:"Unique identifier for the user"`
}

type GetUserParams struct {
	ID string `path:"id" doc:"Unique identifier for the user"`
}

type GetUsersParams struct {
	Page    int `query:"page" default:"1"`
	PerPage int `query:"per_page" default:"10"`
}
