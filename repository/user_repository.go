package repository

import (
	"database/sql"
	"go-mysql-cors/domain"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type UserRepository interface {
	GetAllUsers() ([]*domain.User, error)
	GetUserByID(id int) (*domain.User, error)
	CreateUser(user *domain.User) error
	UpdateUser(user *domain.User) error
	DeleteUser(id int) error
}

func GetUserByID(db *sql.DB, id int) (*domain.User, error) {
	query := "SELECT id, name, email, created_at FROM users WHERE id = ?"
	row := db.QueryRow(query, id)
	var user domain.User
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func GetAllUsers(db *sql.DB) ([]domain.User, error) {
	query := "SELECT id, name, email, created_at FROM users"
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var user domain.User
		err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

func CreateUser(db *sql.DB, user *domain.User) (*domain.User, error) {
	user.CreatedAt = time.Now()
	query := "INSERT INTO users (name, email, created_at) VALUES (?, ?, ?)"
	result, err := db.Exec(query, user.Name, user.Email, user.CreatedAt)

	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	newUser := &domain.User{
		ID:        uint(id),
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}

	return newUser, nil
}

func UpdateUser(db *sql.DB, user *domain.User) error {
	query := "UPDATE users SET name = ?, email = ? WHERE id = ?"
	_, err := db.Exec(query, user.Name, user.Email, user.ID)
	if err != nil {
		return err
	}

	return nil
}

func DeleteUser(db *sql.DB, id int) error {
	query := "DELETE FROM users WHERE id = ?"
	_, err := db.Exec(query, id)
	if err != nil {
		return err
	}

	return nil
}
