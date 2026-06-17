package database

import (
	"database/sql"
	_ "embed"
)

type Handler struct {
	DB *sql.DB
}

//go:embed queries/create-users-table.sql
var createUsersTable string

func (h *Handler) SeedDB() error {
	tx, err := h.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(createUsersTable)
	if err != nil {
		return err
	}

	return tx.Commit()
}
