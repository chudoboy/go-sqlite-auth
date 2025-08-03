package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func main() {

	db, err := sql.Open("sqlite3", "./users.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var inputEmail, inputPassword string
	fmt.Print("Введите email: ")
	fmt.Scanln(&inputEmail)
	fmt.Print("Введите пароль: ")
	fmt.Scanln(&inputPassword)

	var storedPassword string
	err = db.QueryRow("SELECT password FROM users WHERE email = ?", inputEmail).Scan(&storedPassword)

	if err == sql.ErrNoRows {
		fmt.Println("Пользователь не найден")
	} else if err != nil {
		log.Fatal("Ошибка при запросе:", err)
	} else if storedPassword != inputPassword {
		fmt.Println("Пароль неверный")
	} else {
		fmt.Println("Пароль верный")
	}
}
