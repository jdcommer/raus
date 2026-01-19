package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	services := []string{
		"MagicalService",
		"MicroController",
		"PlatoFacade",
		"CrazyChattyService",
		"DevNullRepository",
		"LoginService",
	}

	i := 0
	for {
		// Pick a random service
		service := services[rand.Intn(len(services))]

		// Current timestamp
		ts := time.Now().Format("01/02/2006, 3:04:05 PM")

		// Simulate NestJS colored output
		// Green [Nest] pid, Yellow [Service]
		// \x1b[32m = Green, \x1b[33m = Yellow, \x1b[0m / \x1b[39m = Reset
		fmt.Printf("\x1b[32m[Nest] 1234\x1b[0m - %s   DEBUG \x1b[33m[%s]\x1b[39m Log message sequence %d\n", ts, service, i)

		// Every 5 messages, print a JSON object
		if i%5 == 0 {
			fmt.Printf("\x1b[32m[Nest] 1234\x1b[0m - %s   DEBUG \x1b[33m[%s]\x1b[39m Object(2) {\n", ts, service)
			fmt.Printf("  id: 'a1b2c3d4',\n")
			fmt.Printf("  count: %d\n", i)
			fmt.Printf("}\n")
		}

		i++
		time.Sleep(500 * time.Millisecond)

		// Every 20 lines, simulate a pause (testing blocking/buffer handling)
		if i%20 == 0 {
			// fmt.Printf("--- Simulating %d second pause ---\n", 5)
			time.Sleep(5 * time.Second)
		}
	}
}
