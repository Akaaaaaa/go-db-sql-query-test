package main

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func Test_SelectClient_WhenOk(t *testing.T) {
	db, err := sql.Open("sqlite", "demo.db")
	if err != nil {
		t.Errorf("Error database: %v", err)
		return
	}
	defer db.Close()
	clientID := 1
	client, err := selectClient(db, clientID)
	if err != nil {
		t.Errorf("Error func: %v", err)
	}
	if client.ID != clientID {
		t.Errorf("ID err: want %d, give %d", clientID, client.ID)
	}

	if client.FIO == "" {
		t.Errorf("FIO empty")
	}

	if client.Login == "" {
		t.Errorf("Logig empty")
	}

	if client.Birthday == "" {
		t.Errorf("Birthday empty")
	}

	if client.Email == "" {
		t.Errorf("Email empty")
	}
}

func Test_SelectClient_WhenNoClient(t *testing.T) {
	// настройте подключение к БД
	db, err := sql.Open("sqlite", "demo.db")
	if err != nil {
		t.Errorf("Error database: %v", err)
		return
	}
	defer db.Close()
	clientID := -1
	client, err := selectClient(db, clientID)
	if err == nil {
		t.Errorf("Error client: %v", err)
		return
	}

	if client.ID != 0 {
		t.Errorf("ID should be empty, but give: %d", client.ID)
	}

	if client.FIO != "" {
		t.Errorf("FIO should be empty, but give: %s", client.FIO)
	}

	if client.Login != "" {
		t.Errorf("Login should be empty, but give: %s", client.Login)
	}

	if client.Birthday != "" {
		t.Errorf("Birthday should be empty, but give: %s", client.Birthday)
	}

	if client.Email != "" {
		t.Errorf("Email should be empty, but give: %s", client.Email)
	}

	// напиши тест здесь
}

func Test_InsertClient_ThenSelectAndCheck(t *testing.T) {
	// настройте подключение к БД
	db, err := sql.Open("sqlite", "demo.db")
	if err != nil {
		t.Errorf("Error database: %v", err)
		return
	}
	defer db.Close()
	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}
	id, err := insertClient(db, cl)
	if err != nil {
		t.Errorf("Cant add client: %v", err)
		return
	}
	if id == 0 {
		t.Errorf("ID not be equal to 0")
		return
	}

	cl.ID = id

	defer deleteClient(db, cl.ID)

	givClient, err := selectClient(db, cl.ID)
	if err != nil {
		t.Errorf("Cant search client with ID: %d : %v", cl.ID, err)
		return
	}

	if givClient.ID != cl.ID {
		t.Errorf("ID: want %d, give %d", cl.ID, givClient.ID)
	}
	if givClient.FIO != cl.FIO {
		t.Errorf("FIO: want %s, give %s", cl.FIO, givClient.FIO)
	}
	if givClient.Login != cl.Login {
		t.Errorf("Login: want %s, give %s", cl.Login, givClient.Login)
	}
	if givClient.Birthday != cl.Birthday {
		t.Errorf("Email: want %s, give %s", cl.Birthday, givClient.Birthday)
	}
	if givClient.Email != cl.Email {
		t.Errorf("Email: want %s, give %s", cl.Email, givClient.Email)
	}
	// напиши тест здесь
}

func Test_InsertClient_DeleteClient_ThenCheck(t *testing.T) {
	// настройте подключение к БД
	db, err := sql.Open("sqlite", "demo.db")
	if err != nil {
		t.Errorf("Error database: %v", err)
		return
	}
	defer db.Close()
	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	id, err := insertClient(db, cl)
	if err != nil {
		t.Errorf("Cant add Client: %v", err)
		return
	}
	if id == 0 {
		t.Errorf("Id not be equal to 0")
		return
	}
	cl.ID = id

	_, err = selectClient(db, cl.ID)
	if err != nil {
		t.Errorf("Couldnt find the client before deleting: %v", err)
		return
	}

	err = deleteClient(db, cl.ID)
	if err != nil {
		t.Errorf("Couldnt search client: %v", err)
		return
	}
	_, err = selectClient(db, cl.ID)
	if err == nil {
		t.Errorf("There must be an error because the client no longer exists.")
		return
	}
	// напиши тест здесь
}
