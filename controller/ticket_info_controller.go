package controller

import (
	"izzy-poc/model"
	"izzy-poc/usecase"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ticketInfoController struct {
	ticketUseCase usecase.TicketInfoUseCase
}

func NewTicketController(usecase usecase.TicketInfoUseCase) ticketInfoController {
	return ticketInfoController{
		ticketUseCase: usecase,
	}
}

func (controller *ticketInfoController) GetTicketById(c *gin.Context) {
	id := c.Param("ticket_id")

	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Id produto nao pode ser vazio",
		})
	}

	ticket_id, err := strconv.Atoi(id)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Id tem que ser um numero",
		})
	}

	ticket, err := controller.ticketUseCase.GetTicketById(ticket_id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "O servidor teve um erro processando sua requisicao",
		})
	}

	if ticket == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "Produto nao foi encontrado na base de dados",
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Produto retornado",
		"data":    ticket,
	})

}

func (controller *ticketInfoController) GetAllTickets(c *gin.Context) {

	tickets, err := controller.ticketUseCase.GetAllTickets()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"data": tickets,
	})
}

func (controller *ticketInfoController) SaveTicket(c *gin.Context) {

	var ticket model.TicketInfo

	if err := c.BindJSON(&ticket); err != nil {
		c.JSON(http.StatusBadRequest, err)
		return
	}

	insertedTicket, err := controller.ticketUseCase.SaveTicket(ticket)

	if err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusCreated, insertedTicket)

}
