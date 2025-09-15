package usecase

import (
	"crypto/sha256"
	"encoding/hex"
	"izzy-poc/model"
	"izzy-poc/repository"
	"log"
)

type AuthenticationUseCase struct {
	AuthenticationRepository repository.AuthenticationRepository
}

func NewAuthenticationUseCase(repository repository.AuthenticationRepository) AuthenticationUseCase {
	return AuthenticationUseCase{
		AuthenticationRepository: repository,
	}
}

func hashStringValue(valueToHash string) string {
	log.Println(valueToHash)

	h := sha256.New()

	h.Write([]byte(valueToHash))

	hashed := h.Sum(nil)

	return hex.EncodeToString(hashed)
}

func (usecase *AuthenticationUseCase) SaveLogin(authentication *model.AuthenticationModel) (int, error) {

	authentication.Password = string(hashStringValue(authentication.Password))

	id, err := usecase.AuthenticationRepository.SaveLogin(authentication)

	if err != nil {
		log.Println(err)
		return 0, err
	}

	return id, nil
}
