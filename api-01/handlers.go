package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// countRequest raises the level of a registered player.
func countRequest(user string) {
	if _, ok := usersSecrets[user]; ok {
		levels[user]++
	}
}

func handlerPing(w http.ResponseWriter, r *http.Request) {
	randomWinner := genRand(1, 30)
	log.Printf("_______________\n")
	log.Printf("handlerPing called:\n")
	setHeaders(w, "GET")

	if r.Method == "GET" {
		printTraffic(r)
		if randomWinner == 1 {
			log.Printf("randomWinner: %s\n", r.RemoteAddr)
			fmt.Fprintf(w, "pong... ping pong... Maybe you should create a new user...")
		} else {
			fmt.Fprintf(w, "pong")
		}
		return
	} else {
		printTraffic(r)
		fmt.Fprint(w, "Only GET requests are accepted")
		return
	}
}

func handlerSignup(w http.ResponseWriter, r *http.Request) {
	log.Printf("_______________\n")
	log.Printf("handlerSignup called:\n")
	setHeaders(w, "POST")

	if r.Method == "POST" {
		printTraffic(r)

		var data Request
		// Parse the JSON body
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			http.Error(w, "Failed to parse JSON body", http.StatusBadRequest)
			return
		}
		log.Printf("Username used : %s\n", data.User)

		if data.User == "" {
			log.Printf("User name is empty\n")
			http.Error(w, "User name is empty", http.StatusBadRequest)
			return
		} else if len(data.User) < 4 {
			log.Printf("User name is too short: %s\n", data.User)
			http.Error(w, "User name is too short, but keep hope, one day, you will get your user to level up", http.StatusBadRequest)
			return
		} else if len(data.User) > 12 {
			log.Printf("User name is too long: %s\n", data.User)
			http.Error(w, "User name is too long, once you got it figured out, maybe try to get your user's secret ?", http.StatusBadRequest)
			return
		} else {
			// Add the user to the array, unless already registered
			if _, ok := usersSecrets[data.User]; !ok {
				users = append(users, data.User)
				usersPoints[data.User] = 100
			}
			// set usersSecrets[data.User] as the key and hash of data.User as the value
			hashUser := sha256.Sum256([]byte(data.User))
			usersSecrets[data.User] = fmt.Sprintf("%x", hashUser)
			countRequest(data.User)
			// Respond with success message
			log.Printf("New user has been saved: %s\n", data.User)
			fmt.Fprintf(w, "All is good, your user has been saved: %s\n", data.User)
			return
		}
	} else {
		printTraffic(r)
		fmt.Fprint(w, "Only POST requests are accepted")
		return
	}
}

func handlerCheck(w http.ResponseWriter, r *http.Request) {
	log.Printf("_______________\n")
	log.Printf("handlerCheck called:\n")
	setHeaders(w, "POST")

	if r.Method == "POST" {
		printTraffic(r)

		var data Request
		// Parse the JSON body
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			http.Error(w, "Failed to parse JSON body", http.StatusBadRequest)
			return
		}
		countRequest(data.User)
		log.Printf("Username used : %s\n", data.User)

		// Check if the user is in the array
		if data.User == "" {
			log.Printf("User name is empty\n")
			http.Error(w, "User name is empty", http.StatusBadRequest)
			return
		} else if len(data.User) < 4 || len(data.User) > 12 {
			log.Printf("User name is too short or too long: %s\n", data.User)
			http.Error(w, "User name is too short or too long", http.StatusBadRequest)
			return
		} else {
			for _, user := range users {
				if user == data.User {
					log.Printf("User found: %s\n", data.User)
					fmt.Fprintf(w, "User found: %s\n", data.User)
					return
				}
			}
		}
	} else {
		printTraffic(r)
		fmt.Fprint(w, "Only POST requests are accepted")
		return
	}
}

func handlerSecret(w http.ResponseWriter, r *http.Request) {
	log.Printf("_______________\n")
	log.Printf("handlerSecret called:\n")
	setHeaders(w, "POST")

	if r.Method == "POST" {
		printTraffic(r)

		var data Request
		// Parse the JSON body
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			http.Error(w, "Failed to parse JSON body", http.StatusBadRequest)
			return
		}
		countRequest(data.User)
		log.Printf("Username used : %s\n", data.User)

		// Check if the user is in the array
		for _, user := range users {
			if user == data.User {
				log.Printf("User found: %s\n", data.User)
				// check if the user is in the map
				if _, ok := usersSecrets[data.User]; ok {
					log.Printf("User secret found: %s\n", usersSecrets[data.User])
					randNumberSpoofer := genRand(1, 10)
					if randNumberSpoofer < 4 {
						fmt.Fprintf(w, "User secret: %s\n", usersSecrets[data.User])
					} else {
						fmt.Fprintf(w, "Really don't feel like working today huh...")
					}
					return
				} else {
					log.Printf("User not found in the map: %s\n", data.User)
					fmt.Fprintf(w, "No secret is attached to this user : %s\n", data.User)
					return
				}
			}
		}
	} else {
		printTraffic(r)
		fmt.Fprint(w, "Only POST requests are accepted")
		return
	}
}

func handlerLevel(w http.ResponseWriter, r *http.Request) {
	log.Printf("_______________\n")
	log.Printf("handlerUserPoints called:\n")
	setHeaders(w, "POST")

	if r.Method == "POST" {
		printTraffic(r)

		var data AuthRequest
		// Parse the JSON body
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			http.Error(w, "Failed to parse JSON body", http.StatusBadRequest)
			return
		}
		log.Printf("Username used : %s\n", data.User)

		// Check if the user is in the array
		for _, user := range users {
			if user == data.User {
				log.Printf("User found: %s\n", data.User)
				// check if the user is in the map
				if _, ok := usersSecrets[data.User]; ok {
					log.Printf("User secret found: %s\n", usersSecrets[data.User])
					// heck if the user secret matches the one in the map
					if usersSecrets[data.User] == data.Secret {
						log.Printf("User secret matches the one in the map: %s\n", data.Secret)
						fmt.Fprintf(w, "Level: %d\n", levels[data.User])
						return
					} else {
						log.Printf("User secret does not match the one in the map: %s\n", data.Secret)
						fmt.Fprintf(w, "Wrong secret for this user: %s\n", data.User)
						return
					}
				} else {
					log.Printf("User not found in the map: %s\n", data.User)
					fmt.Fprintf(w, "No secret is attached to this user : %s\n", data.User)
					return
				}
			}
		}
	} else {
		printTraffic(r)
		fmt.Fprint(w, "Only POST requests are accepted")
		return
	}
}

func handlerUserPoints(w http.ResponseWriter, r *http.Request) {
	log.Printf("_______________\n")
	log.Printf("handlerUserPoints called:\n")
	setHeaders(w, "POST")

	if r.Method == "POST" {
		printTraffic(r)

		var data AuthRequest
		// Parse the JSON body
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			http.Error(w, "Failed to parse JSON body", http.StatusBadRequest)
			return
		}
		countRequest(data.User)
		log.Printf("Username used : %s\n", data.User)

		// Check if the user is in the array
		for _, user := range users {
			if user == data.User {
				log.Printf("User found: %s\n", data.User)
				// check if the user is in the map
				if _, ok := usersSecrets[data.User]; ok {
					log.Printf("User secret found: %s\n", usersSecrets[data.User])
					// check if the user secret matches the one in the map
					if usersSecrets[data.User] == data.Secret {
						log.Printf("User secret matches the one in the map: %s\n", data.Secret)
						fmt.Fprintf(w, "User points: %s\n%d\n", data.User, usersPoints[data.User])
						return
					} else {
						log.Printf("User secret does not match the one in the map: %s\n", data.Secret)
						fmt.Fprintf(w, "Wrong secret for this user: %s\n", data.User)
						return
					}
				} else {
					log.Printf("User not found in the map: %s\n", data.User)
					fmt.Fprintf(w, "No secret is attached to this user : %s\n", data.User)
					return
				}
			}
		}
	} else {
		printTraffic(r)
		fmt.Fprint(w, "Only POST requests are accepted")
	}
}
