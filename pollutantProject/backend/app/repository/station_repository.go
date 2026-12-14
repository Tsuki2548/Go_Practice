package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"pollutant/app/model"
	"strings"
)

type stationRepositoryAir4thai struct {
	client *http.Client
	url    string
}

//go:generate mockery --name StationRepositoryAir4thai --output ./mocks
type StationRepositoryAir4thai interface {
	GetStations(ctx context.Context) (*model.StationsAir4thai, error)
	GetStationsByType(ctx context.Context, stationType string) (*model.StationsAir4thai, error)
}

func NewStationRepositoryAir4thai(client *http.Client, url string) StationRepositoryAir4thai {
	return stationRepositoryAir4thai{client: client, url: url}
}

func (repo stationRepositoryAir4thai) GetStations(ctx context.Context) (*model.StationsAir4thai, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		repo.url,
		nil,
	)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")
	resp, err := repo.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Air4Thai returned %s", resp.Status)
	}

	result := model.StationsAir4thai{}
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (repo stationRepositoryAir4thai) GetStationsByType(ctx context.Context, stationType string) (*model.StationsAir4thai, error) {
	result, err := repo.GetStations(ctx)
	if err != nil {
		return nil, err
	}

	stations := []model.StationAir4thai{}
	for _, station := range result.Stations {
		if strings.EqualFold(station.StationType, stationType) {
			stations = append(stations, station)
		}
	}

	output := model.StationsAir4thai{
		Stations: stations,
	}

	return &output, nil
}
