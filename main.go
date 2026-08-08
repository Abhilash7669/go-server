package main

import (
	"fmt"
	"net/http"

	"github.com/Abhilash7669/user_management/users"
)

type api struct {
	addr string
}

const PORT = ":5050"

var MyUsers = []users.User{
	{Id: "1", Name: "Abhilash", Password: "Kaizen47$"},
	{Id: "2", Name: "Abhilash", Password: "Kaizen47$"},
	{Id: "3", Name: "Abhilash", Password: "Kaizen47$"},
}

func main() {

	s := &api{
		addr: PORT,
	}

	MyUsers = append(MyUsers[:1], MyUsers[2:3]...)

	fmt.Print(MyUsers)

	// initialize multiplexer
	// it converts multiple requests into one
	/*
		multi - many, plexing - scaffolding into one
	*/

	mux := http.NewServeMux()

	server := &http.Server{
		Addr:    s.addr,
		Handler: mux,
	}

	userHandler := &users.User{}

	mux.HandleFunc("GET /users", userHandler.GetUsers)
	mux.HandleFunc("GET  /users/{userId}", userHandler.GetUser)
	mux.HandleFunc("POST /user", userHandler.CreateUser)
	mux.HandleFunc("DELETE /users/{userId}", userHandler.DeleteUser)

	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}

}
