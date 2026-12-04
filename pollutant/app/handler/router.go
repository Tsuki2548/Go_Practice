package handler

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

type HttpServer struct {
	server         *echo.Echo
	stationHandler StationHandler
}

func NewHttpServer(
	server *echo.Echo,
	stationHandler StationHandler,
) *HttpServer {
	HttpServer := &HttpServer{
		server:         server,
		stationHandler: stationHandler,
	}

	HttpServer.InitRoutes()

	return HttpServer
}

func (s *HttpServer) InitRoutes() {
	app := s.server

	rootCtx := app.Group("")

	rootCtx.Use(middleware.RequestLogger())
	rootCtx.Use(middleware.Recover())

	api := rootCtx.Group("/pollutant/api")

	v1 := api.Group("/v1")

	v1.GET("/stations", s.stationHandler.GetStations)
	v1.GET("/stations/type", s.stationHandler.GetStationsByStationType)
	v1.GET("/stations/stationstype", s.stationHandler.GetTypeOfStations)
}

func (s *HttpServer) Start(address string) error {
	return s.server.Start(address)
}
