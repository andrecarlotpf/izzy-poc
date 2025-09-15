package usecase

import (
	"io"
	"izzy-poc/model"
	"izzy-poc/repository"
	"log"

	"gopkg.in/gomail.v2"

	qrcode "github.com/skip2/go-qrcode"
)

type TicketInfoUseCase struct {
	ticketInfoRepository repository.TicketInfoRepository
}

func NewTicketInfoUseCase(repository repository.TicketInfoRepository) TicketInfoUseCase {
	return TicketInfoUseCase{
		ticketInfoRepository: repository,
	}
}

func generateQRCode(ticketInfo model.TicketInfo, subject string, body string, fromEmail string, toEmail string) error {

	// TODO ADD ID in the QRCODE data
	qrcodeData := ticketInfo.Name + "||" + ticketInfo.Showdate + "||" + ticketInfo.Cpf

	png, err := qrcode.Encode(qrcodeData, qrcode.Medium, 256)

	if err != nil {
		log.Println(err)
		return err
	}

	m := gomail.NewMessage()
	m.SetHeader("From", fromEmail)
	m.SetHeader("To", toEmail)
	m.SetHeader("Subject", subject)
	m.SetBody("text/plain", body)

	m.Attach("ticket.png", gomail.SetCopyFunc(func(w io.Writer) error {
		_, err := w.Write(png)
		return err
	}))

	d := gomail.NewDialer("smtp.gmail.com", 587, fromEmail, "vahf micv bvpb edkw")

	if err := d.DialAndSend(m); err != nil {
		log.Println("Failed to send email:", err)
		return err
	}

	return nil
}

func (usecase *TicketInfoUseCase) GetAllTickets() ([]model.TicketInfo, error) {
	return usecase.ticketInfoRepository.GetAllTickets()
}

func (usecase *TicketInfoUseCase) GetTicketById(id int) (*model.TicketInfo, error) {
	ticket, err := usecase.ticketInfoRepository.GetTicketById(id)

	if err != nil {
		return nil, err
	}
	return ticket, nil
}

func (usecase *TicketInfoUseCase) SaveTicket(ticket model.TicketInfo) (model.TicketInfo, error) {
	id, err := usecase.ticketInfoRepository.SaveTicket(&ticket)

	if err != nil {
		log.Println(err)
		return model.TicketInfo{}, err
	}

	// TODO Parametrize These fields
	err = generateQRCode(ticket, "SUBJECT FIELD", "BODY FIELD", "andre98.ctpf@gmail.com", "andre98.ctpf@gmail.com")

	if err != nil {
		log.Fatal("Error sending email:", err)
	}

	ticket.ID = id

	return ticket, nil
}
