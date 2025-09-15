package main

import (
	"izzy-poc/controller"
	"izzy-poc/db"
	"izzy-poc/repository"
	"izzy-poc/usecase"

	"github.com/gin-gonic/gin"
)

type Ping struct {
	Valor1 int `json:"valor1"`
}

func main() {

	dbConnection, err := db.ConnectDB()
	if err != nil {
		panic(err)
	}

	// TODO Entender como exportar essa galera
	// TODO adicionar authentication no header
	TicketRepository := repository.NewTicketInfoRepository(dbConnection)
	TicketUseCase := usecase.NewTicketInfoUseCase(TicketRepository)
	TicketController := controller.NewTicketController(TicketUseCase)

	AuthenticationRepository := repository.NewAuthenticationRepository(dbConnection)
	AuthenticationUseCase := usecase.NewAuthenticationUseCase(AuthenticationRepository)
	AuthenticationController := controller.NewAuthenticationController(AuthenticationUseCase)

	router := gin.Default()
	router.GET("/tickets/all", TicketController.GetAllTickets)
	router.GET("/tickets/id/:ticket_id", TicketController.GetTicketById)
	router.POST("/tickets/create", TicketController.SaveTicket)

	router.POST("/authentication/save", AuthenticationController.SaveLogin)
	// TODO GET criarToken (login)
	// TODO GET validaToken (checar ingresso)
	router.Run(":8000")
}
