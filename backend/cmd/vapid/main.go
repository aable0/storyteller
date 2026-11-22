// Command vapid prints a new VAPID key pair for Web Push, in the form
// backend/.env and the production .env expect:
//
//	go run ./cmd/vapid
//
// Generate it once per server and keep it: a new pair makes every
// browser's existing subscription useless (they have to turn
// notifications off and on again).
package main

import (
	"fmt"
	"log"

	"github.com/SherClockHolmes/webpush-go"
)

func main() {
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		log.Fatalf("generate VAPID keys: %v", err)
	}
	fmt.Printf("VAPID_PUBLIC_KEY=%s\nVAPID_PRIVATE_KEY=%s\n", public, private)
}
