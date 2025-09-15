package repository

import (
	"database/sql"
	"izzy-poc/model"
	"log"
)

type AuthenticationRepository struct {
	connection *sql.DB
}

func NewAuthenticationRepository(connection *sql.DB) AuthenticationRepository {
	return AuthenticationRepository{
		connection: connection,
	}
}

func (repository *AuthenticationRepository) SaveLogin(authentication *model.AuthenticationModel) (int, error) {

	query, err := repository.connection.Prepare(
		"INSERT INTO login(login, password) VALUES ($1, $2) RETURNING id",
	)

	if err != nil {
		log.Println(err)
		return 0, err
	}

	var id int
	err = query.QueryRow(&authentication.Login, &authentication.Password).Scan(&id)

	if err != nil {
		log.Println(err)
		return 0, err
	}

	return id, nil
}
