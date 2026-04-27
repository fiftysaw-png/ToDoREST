package main

import (
	"fmt"
	"restapi/http"
	"restapi/todo"
)

func main() {
	todoList := todo.NewList()
	httpHandlers := http.NewHTTPHandlers(todoList)
	httpServer := http.NewHTTPServer(httpHandlers)

	err := httpServer.StartServer()
	if err != nil{
		fmt.Println("Failed to start HTTP-server: ", err)
	}
}