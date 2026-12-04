package main

import (
	"fmt"
	"log"
	"net/http"
	"pollutant/app/config"
	"pollutant/app/handler"
	"pollutant/app/repository"
	"pollutant/app/service"

	"github.com/labstack/echo/v5"
)

func main() {
	conf, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}

	client := &http.Client{
		Timeout: conf.External.Air4thai.Timeout,
	}

	stationRepository := repository.NewStationRepositoryAir4thai(client, conf.External.Air4thai.URL)
	stationService := service.NewStationService(stationRepository)
	stationHandler := handler.NewStationHandler(stationService)

	e := echo.New()

	httpServer := handler.NewHttpServer(
		e,
		stationHandler,
	)

	address := fmt.Sprintf(":%d", conf.App.Port)
	err = httpServer.Start(address)
	if err != nil {
		log.Fatal(err)
	}
}
