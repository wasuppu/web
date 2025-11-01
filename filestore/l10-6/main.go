package main

import (
	"filestore/router"
)

func main() {
	route := router.Router()
	route.Run("0.0.0.0:8080")
}
