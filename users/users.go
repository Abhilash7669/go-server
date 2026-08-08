package users

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type User struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	Password string `json:"-"`
}

type UserRes struct {
	Message string `json:"message"`
	Status  bool   `json:"status"`
}

var MyUsers = []User{
	{Id: "1", Name: "Abhilash", Password: "Kaizen47$"},
}

func (u *User) GetUsers(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// need to encode json to send
	// tell client we are sending json by stating in the header
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(MyUsers); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)

}

func (u *User) GetUser(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userId := r.PathValue("userId")

	if userId == "" {
		http.Error(w, "no user id found", http.StatusBadRequest)
		return
	}

	// find user
	var myUser *User
	for i := range MyUsers {
		if MyUsers[i].Id == userId {
			myUser = &MyUsers[i]
		}
	}

	if myUser == nil {
		http.Error(w, "No user found", http.StatusNotFound)
		return
	}

	// encode json
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(myUser); err != nil {
		fmt.Println(err)
		return
	}

	w.WriteHeader(http.StatusOK)

}

func (u *User) DeleteUser(w http.ResponseWriter, r *http.Request) {

	var userId = r.PathValue("userId")

	if userId == "" {
		http.Error(w, "No user id found", http.StatusBadRequest)
		return
	}

	var foundUser bool = false

	// find user and handle conditions
	for i := range MyUsers {
		if MyUsers[i].Id == userId {
			MyUsers = append(MyUsers[:i], MyUsers[i+1:]...)
			foundUser = true
			break
		}
	}

	if !foundUser {
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(UserRes{Message: "User not Found", Status: false}); err != nil {
			fmt.Println("[error]: Could not encode json")
			return
		}

		w.WriteHeader(http.StatusNotFound)
		return
	}

	fmt.Println(MyUsers)

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(UserRes{Message: "Deleted User", Status: false}); err != nil {
		fmt.Println("[error]: Could not encode json")
		return
	}

}

func (u *User) CreateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var oneUser User

	// decode the body
	if err := json.NewDecoder(r.Body).Decode(&oneUser); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	fmt.Printf("[data]: name: %v, id: %v, password: %v\n", oneUser.Name, oneUser.Id, oneUser.Password)

	MyUsers = append(MyUsers, oneUser)

	// reply to client
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(UserRes{Status: true, Message: "Created user successfully"}); err != nil {
		return
	}

}
