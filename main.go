package main

import (
	"log"
	"net/smtp"

	amqp "github.com/rabbitmq/amqp091-go"
)

const RabbitMQURL = "amqps://izeppwem:jtcguN6YOUv2T-wFAyl32Trsjic7HvfQ@armadillo.rmq.cloudamqp.com/izeppwem"

const (
	SMTPHost     = "sandbox.smtp.mailtrap.io"
	SMTPPort     = "2525"
	SMTPUser     = "93a933a91cdd66"
	SMTPPassword = "73ae3724c9ca2a"
)

func main() {
	connectRabbitMQ, err := amqp.Dial(RabbitMQURL)
	failOnError(err, "Gagal connect ke RabbitMQ")
	defer connectRabbitMQ.Close()

	channelRabbitMQ, err := connectRabbitMQ.Channel()
	failOnError(err, "Gagal membuka channel")
	defer channelRabbitMQ.Close()

	q, err := channelRabbitMQ.QueueDeclare(
		"notification_queue", // name
		true,                 // durable
		false,                // delete when unused
		false,                // exclusive
		false,                // no-wait
		nil,                  // arguments
	)
	failOnError(err, "Gagal declare queue")

	msgs, err := channelRabbitMQ.Consume(
		q.Name, // queue
		"",     // consumer
		true,   // auto-ack
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	failOnError(err, "Gagal register consumer")

	log.Println("🚀 Notification Service Berjalan...")
	log.Println("📬 Menunggu pesan untuk kirim email...")

	forever := make(chan bool)

	go func() {
		for d := range msgs {
			log.Printf("📩 DITERIMA: %s", d.Body)

			sendEmail(string(d.Body))
		}
	}()

	<-forever
}

func sendEmail(messageBody string) {
	auth := smtp.PlainAuth("", SMTPUser, SMTPPassword, SMTPHost)

	to := []string{"pelamar@example.com"}

	msg := []byte("To: pelamar@example.com\r\n" +
		"Subject: Status Lamaran Kerja\r\n" +
		"\r\n" +
		"Halo!\r\n\r\n" +
		"Kami menerima update baru: \r\n" +
		messageBody + "\r\n\r\n" +
		"Salam,\r\nTim HRD")

	addr := SMTPHost + ":" + SMTPPort
	err := smtp.SendMail(addr, auth, "noreply@jobportal.com", to, msg)

	if err != nil {
		log.Printf("❌ GAGAL KIRIM EMAIL: %s", err)
	} else {
		log.Printf("✅ EMAIL TERKIRIM KE MAILTRAP!")
	}
}

func failOnError(err error, msg string) {
	if err != nil {
		log.Fatalf("%s: %s", msg, err)
	}
}
