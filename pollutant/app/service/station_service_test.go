package service_test

import (
	"context"
	"errors"
	"pollutant/app/model"
	"pollutant/app/repository/mocks"
	"pollutant/app/service"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type StationServiceTestSuite struct {
	suite.Suite
	ctx  context.Context
	repo *mocks.StationRepositoryAir4thai
	svc  service.StationService
}

func (s *StationServiceTestSuite) SetupSuite() {
	s.ctx = context.Background()
}

func TestStationServiceTestSuite(t *testing.T) {
	suite.Run(t, new(StationServiceTestSuite))
}

func (s *StationServiceTestSuite) TestGetStations() {
	aqiLast := model.AQILastAir4thai{
		Date: "2026-12-03",
		Time: "09:00",
		PM25: model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
		PM10: model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
		O3:   model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
		CO:   model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
		NO2:  model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
		SO2:  model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
		AQI:  model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
	}

	station := model.StationAir4thai{
		StationID:   "01t",
		NameTH:      "สถานีทดสอบ 1",
		NameEN:      "Test Station 1",
		AreaTH:      "พื้นที่ทดสอบ 1",
		AreaEN:      "TEst Area 1",
		StationType: "GROUND",
		Latitude:    "9.0000000",
		Longitude:   "90.0000000",
		AQILast:     aqiLast,
	}

	type tests struct {
		name       string
		repoResult *model.StationsAir4thai
		repoError  error
		want       []model.StationResponse
	}

	testcase := []tests{
		{
			name: "get stations success",
			repoResult: &model.StationsAir4thai{
				Stations: []model.StationAir4thai{
					station,
				},
			},
			repoError: nil,
			want: []model.StationResponse{
				model.StationResponse(station),
			},
		},
		{
			name: "get stations success zero row",
			repoResult: &model.StationsAir4thai{
				Stations: []model.StationAir4thai{},
			},
			repoError: nil,
			want:      []model.StationResponse{},
		},
		{
			name:      "get stations fail",
			repoError: errors.New("repository Error"),
		},
	}

	for _, currentcase := range testcase {
		s.T().Run(currentcase.name, func(testing *testing.T) {
			//Arrange
			repo := mocks.NewStationRepositoryAir4thai(testing)
			svc := service.NewStationService(repo)
			repo.On("GetStations", s.ctx).Return(currentcase.repoResult, currentcase.repoError)

			//Act
			actual, err := svc.GetStations(s.ctx)

			//Assert
			assert.ErrorIs(testing, currentcase.repoError, err)
			assert.Equal(testing, currentcase.want, actual)
		})
	}
}

func (s *StationServiceTestSuite) TestGetStationsByType() {
	aqiLast := model.AQILastAir4thai{
		Date: "2026-12-03",
		Time: "09:00",
		PM25: model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
		PM10: model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
		O3:   model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
		CO:   model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
		NO2:  model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
		SO2:  model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
		AQI:  model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
	}

	station := model.StationAir4thai{
		StationID:   "01t",
		NameTH:      "สถานีทดสอบ 1",
		NameEN:      "Test Station 1",
		AreaTH:      "พื้นที่ทดสอบ 1",
		AreaEN:      "TEst Area 1",
		StationType: "GROUND",
		Latitude:    "9.0000000",
		Longitude:   "90.0000000",
		AQILast:     aqiLast,
	}

	type tests struct {
		name        string
		repoResult  *model.StationsAir4thai
		repoError   error
		stationType string
		want        []model.StationResponse
	}

	testcase := []tests{
		{
			name: "get stations by type success",
			repoResult: &model.StationsAir4thai{
				Stations: []model.StationAir4thai{
					station,
				},
			},
			repoError:   nil,
			stationType: "GROUND",
			want: []model.StationResponse{
				model.StationResponse(station),
			},
		},
		{
			name: "get stations success by type zero row",
			repoResult: &model.StationsAir4thai{
				Stations: []model.StationAir4thai{},
			},
			repoError:   nil,
			stationType: "MOBILE",
			want:        []model.StationResponse{},
		},
		{
			name:        "get stations by type fail",
			stationType: "GROUND",
			repoError:   errors.New("repository Error"),
		},
	}

	for _, currentcase := range testcase {
		s.T().Run(currentcase.name, func(testing *testing.T) {
			//Arrange
			repo := mocks.NewStationRepositoryAir4thai(testing)
			svc := service.NewStationService(repo)
			repo.On("GetStationsByType", s.ctx, currentcase.stationType).Return(currentcase.repoResult, currentcase.repoError)

			//Actual
			actual, err := svc.GetStationsByType(s.ctx, currentcase.stationType)

			//Assert
			assert.ErrorIs(testing, err, currentcase.repoError)
			assert.Equal(testing, currentcase.want, actual)
		})
	}
}

func (s *StationServiceTestSuite) TestGetStationTypes() {
	aqiLast := model.AQILastAir4thai{
		Date: "2026-12-03",
		Time: "09:00",
		PM25: model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
		PM10: model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
		O3:   model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
		CO:   model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
		NO2:  model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
		SO2:  model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
		AQI:  model.PollutantAir4thai{ColorID: "1", Aqi: "10", Value: "6"},
	}

	station := model.StationAir4thai{
		StationID:   "01t",
		NameTH:      "สถานีทดสอบ 1",
		NameEN:      "Test Station 1",
		AreaTH:      "พื้นที่ทดสอบ 1",
		AreaEN:      "TEst Area 1",
		StationType: "GROUND",
		Latitude:    "9.0000000",
		Longitude:   "90.0000000",
		AQILast:     aqiLast,
	}

	type tests struct {
		name       string
		repoResult *model.StationsAir4thai
		repoError  error
		want       model.TypeOfStations
	}

	testcase := []tests{
		{
			name: "get type of stations",
			repoResult: &model.StationsAir4thai{
				Stations: []model.StationAir4thai{
					station, station,
				},
			},
			repoError: nil,
			want: model.TypeOfStations{
				"GROUND",
			},
		},
		{name: "get type of stations zero row",
			repoResult: &model.StationsAir4thai{
				Stations: []model.StationAir4thai{},
			},
			repoError: nil,
			want:      model.TypeOfStations{},
		},
		{name: "get type of stations fail",
			repoResult: &model.StationsAir4thai{
				Stations: []model.StationAir4thai{},
			},
			repoError: errors.New("repository Error"),
			want:      nil,
		},
	}

	for _, currentcase := range testcase {
		s.T().Run(currentcase.name, func(t *testing.T) {
			//Arrange
			repo := mocks.NewStationRepositoryAir4thai(t)
			svc := service.NewStationService(repo)
			repo.On("GetStations", s.ctx).Return(currentcase.repoResult, currentcase.repoError)

			//Actual
			actual, err := svc.GetStationTypes(s.ctx)

			//Assert
			assert.ErrorIs(t, err, currentcase.repoError)
			assert.Equal(t, currentcase.want, actual)
		})
	}
}
