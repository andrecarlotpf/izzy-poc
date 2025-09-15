package controller

import (
	"izzy-poc/model"
	"izzy-poc/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthenticationController struct {
	authenticationUseCase usecase.AuthenticationUseCase
}

func NewAuthenticationController(authenticationUseCase usecase.AuthenticationUseCase) AuthenticationController {
	return AuthenticationController{
		authenticationUseCase: authenticationUseCase,
	}
}

func (controller *AuthenticationController) SaveLogin(c *gin.Context) {

	var authentication model.AuthenticationModel

	if err := c.BindJSON(&authentication); err != nil {
		c.JSON(http.StatusBadRequest, err)
		return
	}

	if _, err := controller.authenticationUseCase.SaveLogin(&authentication); err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Usuario criado",
	})

}
