// Main package contains a sample sdk integration a user would setup on their client config
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/am2x/africastalking-go"
)

func main() {
	at, err := africastalking.New(
		africastalking.WithCredentials(os.Getenv("USERNAME"), os.Getenv("APIKEY")),
	)
	if err != nil {
		log.Fatal(err)
	}
	var (
		w http.ResponseWriter
		r http.Request
	)
	callbackEvent, err := at.SMS.ParseNotification(africastalking.SMSDeliveryReport, w, &r)
	if err != nil {
		fmt.Println("failed to fetch event callback data")
	}
	fmt.Println(callbackEvent)
}
