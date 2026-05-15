package repository

import (
	"database/sql"
	"errors"

	"minimal-service/internal/model"
)

// ErrNotFound is returned when a user does not exist.
var ErrNotFound = errors.New("user not found")

// UserRepository abstracts database operations on users.
type UserRepository struct {
	db *sql.DB
}

// NewUserRepository creates a new repository backed by the given connection.
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create inserts a new user and returns the created record.
func (r *UserRepository) Create(u *model.User) error {
	return r.db.QueryRow(
		`INSERT INTO users (username, first_name, last_name, email, phone)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		u.Username, u.FirstName, u.LastName, u.Email, u.Phone,
	).Scan(&u.ID)
}

// GetByID returns a user by ID.
func (r *UserRepository) GetByID(id int) (*model.User, error) {
	var u model.User
	err := r.db.QueryRow(
		`SELECT id, username, first_name, last_name, email, phone
		 FROM users WHERE id = $1`, id,
	).Scan(&u.ID, &u.Username, &u.FirstName, &u.LastName, &u.Email, &u.Phone)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &u, err
}

// Update modifies an existing user identified by ID.
// Returns ErrNotFound if no rows were affected.
func (r *UserRepository) Update(id int, u *model.User) error {
	res, err := r.db.Exec(
		`UPDATE users
		 SET username=$1, first_name=$2, last_name=$3, email=$4, phone=$5
		 WHERE id=$6`,
		u.Username, u.FirstName, u.LastName, u.Email, u.Phone, id,
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	u.ID = id
	return nil
}

// Delete removes a user by ID. Returns ErrNotFound if no rows were affected.
func (r *UserRepository) Delete(id int) error {
	res, err := r.db.Exec(`DELETE FROM users WHERE id=$1`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
