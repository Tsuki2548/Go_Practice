package handler

import (
	"log"
	"net/http"
	"pollutant/app/service"
	"strings"

	"github.com/labstack/echo/v5"
)

type stationHandler struct {
	stationSrv service.StationService
}

type StationHandler interface {
	GetStations(c *echo.Context) error
	GetStationsByType(c *echo.Context) error
	GetStationTypes(c *echo.Context) error
}

func NewStationHandler(stationSrv service.StationService) StationHandler {
	return stationHandler{stationSrv: stationSrv}
}

func (handler stationHandler) GetStations(c *echo.Context) error {
	ctx := c.Request().Context()

	stations, err := handler.stationSrv.GetStations(ctx)
	if err != nil {
		log.Printf("failed to get stations: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": "failed to get stations",
		})
	}
	return c.JSON(http.StatusOK, stations)
}

func (handler stationHandler) GetStationsByType(c *echo.Context) error {
	stationType := strings.TrimSpace(c.QueryParam("type"))
	if stationType == "" {
		log.Println("station type is required")
		return c.NoContent(http.StatusBadRequest)
	}

	ctx := c.Request().Context()

	stations, err := handler.stationSrv.GetStationsByType(ctx, stationType)
	if err != nil {
		log.Printf("failed to get stations: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": "failed to get stations",
		})
	}

	return c.JSON(http.StatusOK, stations)
}

func (handler stationHandler) GetStationTypes(c *echo.Context) error {
	ctx := c.Request().Context()

	types, err := handler.stationSrv.GetStationTypes(ctx)
	if err != nil {
		log.Printf("failed to get type of stations: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": "failed to get type of stations",
		})
	}
	return c.JSON(http.StatusOK, types)
}
