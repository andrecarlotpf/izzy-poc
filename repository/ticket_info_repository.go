package repository

import (
	"database/sql"
	"izzy-poc/model"
	"log"
)

type TicketInfoRepository struct {
	connection *sql.DB
}

func NewTicketInfoRepository(connection *sql.DB) TicketInfoRepository {
	return TicketInfoRepository{
		connection: connection,
	}
}

func (repository *TicketInfoRepository) SaveTicket(ticket *model.TicketInfo) (int, error) {
	var id int
	query, err := repository.connection.Prepare(
		"INSERT INTO ticket_info(name, cpf, showdate)" +
			" VALUES ($1, $2, $3) RETURNING id")

	if err != nil {
		log.Println(err)
		return 0, err
	}

	err = query.QueryRow(&ticket.Name, &ticket.Cpf, &ticket.Showdate).Scan(&id)
	if err != nil {
		log.Println(err)
		return 0, err
	}

	query.Close()
	return id, nil
}

func (repository *TicketInfoRepository) GetTicketById(id int) (*model.TicketInfo, error) {
	query, err := repository.connection.Prepare(
		"SELECT id, name, cpf, used, showdate, created_at, updated_at FROM ticket_info " +
			"WHERE id=$1")

	if err != nil {
		log.Panic(err)
		return nil, err
	}

	var ticketObj model.TicketInfo
	err = query.QueryRow(&id).Scan(
		&ticketObj.ID,
		&ticketObj.Name,
		&ticketObj.Cpf,
		&ticketObj.Used,
		&ticketObj.Showdate,
		&ticketObj.Created_At,
		&ticketObj.Updated_At,
	)

	if err != nil {
		log.Println(err)
		return nil, err
	}
	query.Close()

	return &ticketObj, nil

}

func (repository *TicketInfoRepository) GetAllTickets() ([]model.TicketInfo, error) {

	query := "SELECT id, name, cpf, used, showdate, created_at, updated_at FROM ticket_info"

	rows, err := repository.connection.Query(query)

	if err != nil {
		log.Println(err)
		return []model.TicketInfo{}, err
	}

	var ticketList []model.TicketInfo
	var ticketObj model.TicketInfo
	for rows.Next() {
		err = rows.Scan(
			&ticketObj.ID,
			&ticketObj.Name,
			&ticketObj.Cpf,
			&ticketObj.Used,
			&ticketObj.Showdate,
			&ticketObj.Created_At,
			&ticketObj.Updated_At,
		)

		if err != nil {
			log.Println("Error reading the fields")
			return []model.TicketInfo{}, err
		}

		ticketList = append(ticketList, ticketObj)
	}

	rows.Close()

	return ticketList, nil
}
