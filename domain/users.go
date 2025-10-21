package domain

import "time"

type User struct {
	ID        uint    `json:"id"`
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	CreatedAt time.Time `json:"created_at" column:"created_at"`
}
