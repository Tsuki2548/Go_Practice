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

	for _, c := range testcase {
		s.T().Run(c.name, func(t *testing.T) {
			repo := mocks.NewStationRepositoryAir4thai(t)
			svc := service.NewStationService(repo)

			repo.On("GetStations", s.ctx).Return(c.repoResult, c.repoError)

			actual, err := svc.GetStations(s.ctx)

			assert.ErrorIs(t, c.repoError, err)
			assert.Equal(t, c.want, actual)
		})
	}
}

func (s *StationServiceTestSuite) TestGetStationsByStationType() {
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

	for _, c := range testcase {
		s.T().Run(c.name, func(t *testing.T) {
			repo := mocks.NewStationRepositoryAir4thai(t)
			svc := service.NewStationService(repo)

			repo.On("GetStationsByStationType", s.ctx, c.stationType).Return(c.repoResult, c.repoError)

			actual, err := svc.GetStationsByStationType(s.ctx, c.stationType)

			assert.ErrorIs(t, err, c.repoError)
			assert.Equal(t, c.want, actual)
		})
	}
}

func (s *StationServiceTestSuite) TestGetTypeOfStations() {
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

	for _, c := range testcase {
		s.T().Run(c.name, func(t *testing.T) {
			repo := mocks.NewStationRepositoryAir4thai(t)
			svc := service.NewStationService(repo)

			repo.On("GetStations", s.ctx).Return(c.repoResult, c.repoError)

			actual, err := svc.GetTypeOfStations(s.ctx)

			assert.ErrorIs(t, err, c.repoError)
			assert.Equal(t, c.want, actual)
		})
	}
}

// func (s *StationServiceTestSuite) TestGetStations_Success() {
// 	s.T().Run("get stations success", func(t *testing.T) {
// 		// Arrange
// 		repo := mocks.NewStationRepositoryAir4thai(t)
// 		svc := service.NewStationService(repo)
// 		expected := []model.StationResponse{
// 			{StationID: "01t", NameTH: "สถานีทดสอบ1"},
// 			{StationID: "02t", NameTH: "สถานีทดสอบ2"},
// 		}

// 		repoResult := &model.StationsAir4thai{
// 			Stations: []model.StationAir4thai{
// 				{StationID: "01t", NameTH: "สถานีทดสอบ1"},
// 				{StationID: "02t", NameTH: "สถานีทดสอบ2"},
// 			},
// 		}
// 		repo.On("GetStations", s.ctx).Return(repoResult, nil)

// 		// Act
// 		actual, err := svc.GetStations(s.ctx)

// 		// Assert
// 		assert.Equal(t, actual, expected)
// 		assert.NoError(t, err)
// 	})
// }

// func (s *StationServiceTestSuite) TestGetStations_Fail() {
// 	s.T().Run("get stations fail", func(t *testing.T) {
// 		// Arrange
// 		repo := mocks.NewStationRepositoryAir4thai(t)
// 		svc := service.NewStationService(repo)
// 		expectedError := errors.New("Repository Error")
// 		repo.On("GetStations", s.ctx).Return(nil, expectedError)

// 		// Act
// 		actual, err := svc.GetStations(s.ctx)

// 		// Assert
// 		assert.Nil(t, actual)
// 		assert.ErrorIs(t, err, expectedError)
// 	})
// }

// func (s *StationServiceTestSuite) TestGetStationByType_Success_Found() {
// 	s.T().Run("get stations by type found", func(t *testing.T) {
// 		// Arrange
// 		repo := mocks.NewStationRepositoryAir4thai(t)
// 		svc := service.NewStationService(repo)
// 		stationType := "MOBILE"
// 		expected := []model.StationResponse{
// 			{StationID: "01t", NameTH: "สถานีทดสอบ1", StationType: "MOBILE"},
// 		}

// 		repoResult := &model.StationsAir4thai{
// 			Stations: []model.StationAir4thai{
// 				{StationID: "01t", NameTH: "สถานีทดสอบ1", StationType: "MOBILE"},
// 			},
// 		}
// 		repo.On("GetStationsByStationType", s.ctx, stationType).Return(repoResult, nil)

// 		// Act
// 		actual, err := svc.GetStationsByStationType(s.ctx, stationType)

// 		// Assert
// 		assert.Equal(t, actual, expected)
// 		assert.NoError(t, err)
// 	})
// }

// func (s *StationServiceTestSuite) TestGetStationByType_Success_NotFound() {
// 	s.T().Run("get stations by type not found", func(t *testing.T) {
// 		// Arrange
// 		repo := mocks.NewStationRepositoryAir4thai(t)
// 		svc := service.NewStationService(repo)
// 		stationType := "MOBILE"
// 		expected := []model.StationResponse{}
// 		repoResult := &model.StationsAir4thai{
// 			Stations: []model.StationAir4thai{},
// 		}
// 		repo.On("GetStationsByStationType", s.ctx, stationType).Return(repoResult, nil)

// 		// Act
// 		actual, err := svc.GetStationsByStationType(s.ctx, stationType)

// 		// Assert
// 		assert.Equal(t, actual, expected)
// 		assert.NoError(t, err)
// 	})
// }
