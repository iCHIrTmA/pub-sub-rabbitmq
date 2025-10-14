package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	fmt.Println("Starting Peril server...")

	connectString := "amqp://guest:guest@localhost:5672/"
	conn, err := amqp.Dial(connectString)
	if err != nil {
		log.Fatalf("error creating connection: %v", err)
	}

	defer conn.Close()

	fmt.Println("Connection successful")
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt)
	select {
	case sig := <-sigs:
		fmt.Println("Received signal:", sig)
		fmt.Println("Shutting down....")
		conn.Close()
		os.Exit(0)
	}

}
