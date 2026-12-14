package service

import (
	"context"
	"pollutant/app/model"
	"pollutant/app/repository"
)

type stationService struct {
	stationRepo repository.StationRepositoryAir4thai
}

//go:generate mockery --name StationService --output ./mocks
type StationService interface {
	GetStations(ctx context.Context) ([]model.StationResponse, error)
	GetStationsByType(ctx context.Context, stationType string) ([]model.StationResponse, error)
	GetStationTypes(ctx context.Context) (model.TypeOfStations, error)
}

func NewStationService(stationRepo repository.StationRepositoryAir4thai) StationService {
	return stationService{stationRepo: stationRepo}
}

func (service stationService) GetStations(ctx context.Context) ([]model.StationResponse, error) {
	stations, err := service.stationRepo.GetStations(ctx)
	if err != nil {
		return nil, err
	}

	result := []model.StationResponse{}
	for _, station := range stations.Stations {
		result = append(result, model.StationResponse(station))
	}

	return result, err
}

func (service stationService) GetStationsByType(ctx context.Context, stationType string) ([]model.StationResponse, error) {
	stations, err := service.stationRepo.GetStationsByType(ctx, stationType)
	if err != nil {
		return nil, err
	}

	result := []model.StationResponse{}
	for _, station := range stations.Stations {
		result = append(result, model.StationResponse(station))
	}

	return result, err
}

func (service stationService) GetStationTypes(ctx context.Context) (model.TypeOfStations, error) {
	stations, err := service.GetStations(ctx)
	if err != nil {
		return nil, err
	}

	types := model.TypeOfStations{}
	seen := make(map[string]struct{})

	for _, station := range stations {
		stationType := station.StationType
		_, alreadySeen := seen[stationType]
		if alreadySeen {
			continue
		}

		seen[stationType] = struct{}{}
		types = append(types, stationType)
	}
	return types, nil
}
