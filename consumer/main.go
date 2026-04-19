package main

// "github.com/joho/godotenv"
import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"net/http"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func failOnError(err error, msg string) {
  if err != nil {
    log.Panicf("%s: %s", msg, err)
  }
}

type ClimaEntrada struct {
	Temperatura       float64   `json:"temperatura"`
	Umidade           float64   `json:"umidade"`
	Clima             float64   `json:"clima"`
	ValocidadeDoVento float64   `json:"valocidadeDoVento"`
	Precipitacao      float64   `json:"precipitacao"`
	Timestamp         time.Time  	`json:"timestamp"`
	Localizacao       string    `json:"localizacao"`
}

type ClimaSaida struct {
	Temperatura       float64   `json:"temperatura"`
	Umidade           float64   `json:"umidade"`
	Clima             string    `json:"clima"`
	ValocidadeDoVento float64   `json:"valocidadeDoVento"`
	Precipitacao      float64   `json:"precipitacao"`
	Timestamp         time.Time    `json:"timestamp"`
	Localizacao       string    `json:"localizacao"`
}

var (
	rabbitMQURL string
	nestAPIURL string
	queueName string
)

// err := godotenv.Load("../.env")
// failOnError(err, "falhou ao carregar .env")
func init() {

	rabbitMQURL = os.Getenv("RABBITMQ_URL")
	nestAPIURL  = os.Getenv("NEST_API_URL")
	queueName   = os.Getenv("QUEUE_NAME")

  if rabbitMQURL == "" {
      log.Fatal("Variável RABBITMQ_URL não encontrada no ambiente")
  }

}

func enviarParaNest(dados ClimaSaida) error {
	body, _ := json.Marshal(dados)
	
	resp, err := http.Post(nestAPIURL, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("API retornou status: %d", resp.StatusCode)
	}

	return nil
}

func tentarConexao() *amqp.Connection {
	for {
		log.Printf("Tentando conectar ao RabbitMQ em: %s", rabbitMQURL)
		conn, err := amqp.Dial(rabbitMQURL)
		if err == nil {
			log.Println("Conectado ao RabbitMQ com sucesso!")
			return conn
		}

		log.Printf("RabbitMQ ainda não está pronto (%s). Tentando novamente em 5s...", err)
		time.Sleep(5 * time.Second)
	}
}

func main() {

	conn := tentarConexao()
	defer conn.Close()

	ch, err := conn.Channel()
	failOnError(err, "falha ao abrir canal")
	defer ch.Close()

	_, err = ch.QueueDeclare(
    os.Getenv("QUEUE_NAME"), 
    true,                   
    false,                  
    false,                  
    false,                  
    nil,                    
)
failOnError(err, "Falha ao declarar a fila")

	msgs, err := ch.Consume(
		queueName, "", false, false, false, false, nil,	
	)
	failOnError(err, "falha ao registrar consumer")

	log.Printf(" [*] Aguardando mensagens em %s. Para sair pressione CTRL+C", queueName)

	for d := range msgs {
		log.Printf(" [received] Nova mensagem da fila")

		var entrada ClimaEntrada
		if err:= json.Unmarshal(d.Body, &entrada); err != nil {
			log.Printf(" [error] Dados inválidos: %v", err)
			d.Nack(false, false)
			continue
		}

		saida := ClimaSaida{
				Temperatura:       entrada.Temperatura,
        Umidade:           entrada.Umidade,
        Clima:             traduzirCodigoClima(int(entrada.Clima)),
        ValocidadeDoVento: entrada.ValocidadeDoVento,
        Precipitacao:      entrada.Precipitacao,
        Timestamp:         entrada.Timestamp,
        Localizacao:       entrada.Localizacao,
		}

		if err := enviarParaNest(saida); err != nil {
			log.Printf(" [retry] Erro ao enviar para API: %v", err)
			time.Sleep(2 * time.Second)
			d.Nack(false, true) 
		} else {
			log.Printf(" [success] Dados de %s salvos no MongoDB via NestJS", saida.Localizacao)
			d.Ack(false) 
		}
	}

}

func traduzirCodigoClima(codigo int) string {
	switch codigo {
	case 0:
		return "Céu limpo"
	case 1, 2, 3:
		return "Principalmente limpo, parcialmente nublado e encoberto"
	case 45, 48:
		return "Nevoeiro e depósito de nevoeiro de rima"
	case 51, 53, 55:
		return "Chuvisco: Intensidade leve, moderada e densa"
	case 56, 57:
		return "Chuvisco congelante: Intensidade leve e densa"
	case 61, 63, 65:
		return "Chuva: Intensidade leve, moderada e forte"
	case 66, 67:
		return "Chuva congelante: Intensidade leve e forte"
	case 71, 73, 75:
		return "Queda de neve: Intensidade leve, moderada e forte"
	case 77:
		return "Grãos de neve"
	case 80, 81, 82:
		return "Pancadas de chuva: Leves, moderadas e violentas"
	case 85, 86:
		return "Pancadas de neve leves e fortes"
	case 95:
		return "Trovoada: Leve ou moderada"
	case 96, 99:
		return "Trovoada com granizo leve e forte"
	default:
		return "Condição desconhecida"
	}
}