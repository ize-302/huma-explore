package users

import (
	"database/sql"
)

type UserRepository struct {
	DB *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{DB: db}
}

func (r *UserRepository) CreateUserRepository(input *CreateUserRequest) (*User, error) {
	var u User
	err := r.DB.QueryRow(`
		INSERT INTO users (name, email) 
		VALUES ($1, $2)
		RETURNING id, name, email, created_at
	`, input.Body.Name, input.Body.Email).Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) UsersCountRepository() (int, error) {
	rows, err := r.DB.Query(`
		SELECT COUNT(id) FROM users	
	`)
	if err != nil {
		return 0, err
	}
	var count int
	for rows.Next() {
		count++
	}
	defer rows.Close()
	return count, nil
}

func (r *UserRepository) FetchUsersRepository(page int, perPage int) (int, *[]User, error) {
	var users []User
	offset := (page - 1) * perPage

	rows, err := r.DB.Query(`
		SELECT id, name, email, created_at	
		FROM users
		LIMIT $1 
		OFFSET $2
	`, perPage, offset)
	if err != nil {
		return 0, nil, err
	}

	for rows.Next() {
		var u User
		err = rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
		if err != nil {
			return 0, nil, err
		}
		users = append(users, u)
	}
	rows.Close()

	var count int
	rows, err = r.DB.Query(`
		SELECT COUNT(*) FROM users
	`)
	if err != nil {
		return 0, nil, err
	}
	rows.Next()
	rows.Scan(&count)
	return count, &users, err
}

func (r *UserRepository) FetchUserRepository(id string) (*User, error) {
	var u User
	row := r.DB.QueryRow(`
		SELECT id, name, email, created_at
		FROM users
		WHERE id = $1
	`, id)
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) DeleteUserRepository(id string) error {
	var u User
	row := r.DB.QueryRow(`
		DELETE FROM users WHERE id = $1
	`, id)
	err := row.Scan(&u.ID)
	return err
}
