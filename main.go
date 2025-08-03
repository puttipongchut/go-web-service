package main

import (
	"github.com/puttipongchut/go-web-service/routes"
)

func main() {
	router := routes.SetupRouter()
	router.Run()
}
