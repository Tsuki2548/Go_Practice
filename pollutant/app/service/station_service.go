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
	GetStationsByStationType(ctx context.Context, stationType string) ([]model.StationResponse, error)
	GetTypeOfStations(ctx context.Context) (model.TypeOfStations, error)
}

func NewStationService(stationRepo repository.StationRepositoryAir4thai) StationService {
	return stationService{stationRepo: stationRepo}
}

func (s stationService) GetStations(ctx context.Context) ([]model.StationResponse, error) {
	stations, err := s.stationRepo.GetStations(ctx)
	if err != nil {
		return nil, err
	}

	result := []model.StationResponse{}
	for _, station := range stations.Stations {
		result = append(result, model.StationResponse(station))
	}

	return result, err
}

func (s stationService) GetStationsByStationType(ctx context.Context, stationType string) ([]model.StationResponse, error) {
	stations, err := s.stationRepo.GetStationsByStationType(ctx, stationType)
	if err != nil {
		return nil, err
	}

	result := []model.StationResponse{}
	for _, station := range stations.Stations {
		result = append(result, model.StationResponse(station))
	}

	return result, err
}

func (s stationService) GetTypeOfStations(ctx context.Context) (model.TypeOfStations, error) {
	stations, err := s.GetStations(ctx)
	if err != nil {
		return nil, err
	}

	types := model.TypeOfStations{}
	seen := make(map[string]struct{})

	for _, station := range stations {
		stationType := station.StationType
		_, exists := seen[stationType]
		if exists {
			continue
		}

		seen[stationType] = struct{}{}
		types = append(types, stationType)
	}
	return types, nil
}
