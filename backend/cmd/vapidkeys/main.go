// Command vapidkeys prints a new VAPID key pair for Web Push.
//
//	go run ./cmd/vapidkeys >> .env
//
// Generate the keys once and keep them: changing them invalidates every
// device subscription, and members have to turn push on again.
package main

import (
	"fmt"
	"log"

	webpush "github.com/SherClockHolmes/webpush-go"
)

func main() {
	privateKey, publicKey, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("VAPID_PUBLIC_KEY=%s\nVAPID_PRIVATE_KEY=%s\n", publicKey, privateKey)
}
