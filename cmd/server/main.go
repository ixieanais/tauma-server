package main

import (
	"net/http"

	"tauma-server/internal/config"
	"tauma-server/internal/database"
	"tauma-server/internal/handlers/router"
	"tauma-server/internal/middlewares"

	"charm.land/log/v2"

	httpSwagger "github.com/swaggo/http-swagger"

	_ "tauma-server/docs"
)

// @title		tauma
//
// @host		localhost:8924
// @BasePath	/api/v1
func main() {
	if err := config.LoadConfig(); err != nil {
		log.Warn(err)
	}

	db, err := database.Connect()
	if err != nil {
		log.Fatal(err)
	}

	r := router.New(db)

	r.HandleFunc("/swagger/", httpSwagger.WrapHandler)

	wrappedRouter := middlewares.LoggingMiddleware(r)

	log.Info("Started server at :8924")
	if err := http.ListenAndServe(":8924", wrappedRouter); err != nil {
		log.Fatal(err)
	}
}
