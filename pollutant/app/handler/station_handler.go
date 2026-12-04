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
	GetStationsByStationType(c *echo.Context) error
	GetTypeOfStations(c *echo.Context) error
}

func NewStationHandler(stationSrv service.StationService) StationHandler {
	return stationHandler{stationSrv: stationSrv}
}

func (h stationHandler) GetStations(c *echo.Context) error {
	ctx := c.Request().Context()

	stations, err := h.stationSrv.GetStations(ctx)
	if err != nil {
		log.Printf("failed to get stations: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": "failed to get stations",
		})
	}
	return c.JSON(http.StatusOK, stations)
}

func (h stationHandler) GetStationsByStationType(c *echo.Context) error {
	stationType := strings.TrimSpace(c.QueryParam("type"))
	if stationType == "" {
		log.Println("station type is required")
		return c.NoContent(http.StatusBadRequest)
	}

	ctx := c.Request().Context()

	stations, err := h.stationSrv.GetStationsByStationType(ctx, stationType)
	if err != nil {
		log.Printf("failed to get stations: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": "failed to get stations",
		})
	}

	return c.JSON(http.StatusOK, stations)
}

func (h stationHandler) GetTypeOfStations(c *echo.Context) error {
	ctx := c.Request().Context()

	types, err := h.stationSrv.GetTypeOfStations(ctx)
	if err != nil {
		log.Printf("failed to get type of stations: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": "failed to get type of stations",
		})
	}
	return c.JSON(http.StatusOK, types)
}
