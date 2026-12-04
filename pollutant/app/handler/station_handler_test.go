package handler_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"pollutant/app/handler"
	"pollutant/app/model"
	"pollutant/app/service/mocks"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type StationHandlerTestSuite struct {
	suite.Suite
	echo *echo.Context
	ctx  context.Context
	svc  *mocks.StationService
	hdl  handler.StationHandler
}

func (h *StationHandlerTestSuite) SetupSuite() {
	h.ctx = context.Background()
}

func TestStationHandlerTestSuite(t *testing.T) {
	suite.Run(t, new(StationHandlerTestSuite))
}

func (h *StationHandlerTestSuite) TestGetStations() {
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
		name          string
		reqString     string
		serviceResult []model.StationResponse
		serviceErr    error
		wantCode      int
		wantJSON      string
	}

	testcase := []tests{
		{
			name:      "get stations success",
			reqString: "/pollutant/api/v1/stations",
			serviceResult: []model.StationResponse{
				model.StationResponse(station),
			},
			serviceErr: nil,
			wantCode:   http.StatusOK,
			wantJSON: `[
									{
										"stationID": "01t",
										"nameTH": "สถานีทดสอบ 1",
										"nameEN": "Test Station 1",
										"areaTH": "พื้นที่ทดสอบ 1",
										"areaEN": "TEst Area 1",
										"stationType": "GROUND",
										"lat": "9.0000000",
										"long": "90.0000000",
										"forecast": null,
										"AQILast": {
											"date": "2026-12-03",
											"time": "09:00",
											"PM25": {
												"color_id": "1",
												"aqi": "10",
												"value": "6"
											},
											"PM10": {
												"color_id": "1",
												"aqi": "10",
												"value": "6"
											},
											"O3": {
												"color_id": "1",
												"aqi": "10",
												"value": "6"
											},
											"CO": {
												"color_id": "1",
												"aqi": "10",
												"value": "6"
											},
											"NO2": {
												"color_id": "1",
												"aqi": "10",
												"value": "6"
											},
											"SO2": {
												"color_id": "1",
												"aqi": "10",
												"value": "6"
											},
											"AQI": {
												"color_id": "1",
												"aqi": "10",
												"value": "6"
											}
										}
									}
								]`,
		},
		{
			name:          "get stations success zero row",
			reqString:     "/pollutant/api/v1/stations",
			serviceResult: []model.StationResponse{},
			wantCode:      http.StatusOK,
			wantJSON:      `[]`,
		},
		{
			name:       "get stations fail",
			reqString:  "/pollutant/api/v1/stations",
			serviceErr: errors.New("service unavailable"),
			wantCode:   http.StatusInternalServerError,
			wantJSON:   `{"message":"failed to get stations"}`,
		},
	}

	for _, currentcase := range testcase {
		h.T().Run(currentcase.name, func(testing *testing.T) {
			//Arrange
			req := httptest.NewRequest(http.MethodGet, currentcase.reqString, nil).
				WithContext(h.ctx)
			rec := httptest.NewRecorder()
			echoCtx := echo.New().NewContext(req, rec)

			svc := mocks.NewStationService(testing)
			svc.On("GetStations", req.Context()).Return(currentcase.serviceResult, currentcase.serviceErr)
			hdl := handler.NewStationHandler(svc)

			//Actual
			err := hdl.GetStations(echoCtx)

			//Assert
			assert.NoError(testing, err)
			assert.Equal(testing, currentcase.wantCode, rec.Code)
			assert.JSONEq(testing, currentcase.wantJSON, rec.Body.String())
		})
	}
}

func (h *StationHandlerTestSuite) TestGetStationsByType_Case_EmptyType() {
	h.T().Run("get stations by type with empty type", func(t *testing.T) {
		// Arrange
		req := httptest.NewRequest(
			http.MethodGet, "/pollutant/api/v1/stations/type?type=", nil,
		).WithContext(h.ctx)
		rec := httptest.NewRecorder()
		echoCtx := echo.New().NewContext(req, rec)

		svc := mocks.NewStationService(t)
		hdl := handler.NewStationHandler(svc)

		// Actual
		err := hdl.GetStationsByType(echoCtx)

		// Assert
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Empty(t, rec.Body.String())
		svc.AssertNumberOfCalls(t, "GetStationsByType", 0)
	})
}

func (h *StationHandlerTestSuite) TestGetStationsByType() {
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
		name          string
		reqString     string
		serviceResult []model.StationResponse
		serviceErr    error
		stationType   string
		wantCode      int
		wantJSON      string
	}

	testcase := []tests{
		{
			name:      "get stations by type success",
			reqString: "/pollutant/api/v1/stations/type?type=GROUND",
			serviceResult: []model.StationResponse{
				model.StationResponse(station),
			},
			serviceErr:  nil,
			stationType: "GROUND",
			wantCode:    http.StatusOK,
			wantJSON: `[
									{
										"stationID": "01t",
										"nameTH": "สถานีทดสอบ 1",
										"nameEN": "Test Station 1",
										"areaTH": "พื้นที่ทดสอบ 1",
										"areaEN": "TEst Area 1",
										"stationType": "GROUND",
										"lat": "9.0000000",
										"long": "90.0000000",
										"forecast": null,
										"AQILast": {
											"date": "2026-12-03",
											"time": "09:00",
											"PM25": {
												"color_id": "1",
												"aqi": "10",
												"value": "6"
											},
											"PM10": {
												"color_id": "1",
												"aqi": "10",
												"value": "6"
											},
											"O3": {
												"color_id": "1",
												"aqi": "10",
												"value": "6"
											},
											"CO": {
												"color_id": "1",
												"aqi": "10",
												"value": "6"
											},
											"NO2": {
												"color_id": "1",
												"aqi": "10",
												"value": "6"
											},
											"SO2": {
												"color_id": "1",
												"aqi": "10",
												"value": "6"
											},
											"AQI": {
												"color_id": "1",
												"aqi": "10",
												"value": "6"
											}
										}
									}
								]`,
		},
		{
			name:          "get stations by type success zero row",
			reqString:     "/pollutant/api/v1/stations/type?type=MOBILE",
			serviceResult: []model.StationResponse{},
			stationType:   "MOBILE",
			wantCode:      http.StatusOK,
			wantJSON:      `[]`,
		},
		{
			name:        "get stations by type fail",
			reqString:   "/pollutant/api/v1/stations/type?type=GROUND",
			serviceErr:  errors.New("service unavailable"),
			stationType: "GROUND",
			wantCode:    http.StatusInternalServerError,
			wantJSON:    `{"message":"failed to get stations"}`,
		},
	}

	for _, currentcase := range testcase {
		h.T().Run(currentcase.name, func(testing *testing.T) {
			req := httptest.NewRequest(http.MethodGet, currentcase.reqString, nil).
				WithContext(h.ctx)
			rec := httptest.NewRecorder()
			echoCtx := echo.New().NewContext(req, rec)

			svc := mocks.NewStationService(testing)
			svc.On("GetStationsByType", req.Context(), currentcase.stationType).Return(currentcase.serviceResult, currentcase.serviceErr).Once()
			hdl := handler.NewStationHandler(svc)

			err := hdl.GetStationsByType(echoCtx)

			assert.NoError(testing, err)
			assert.Equal(testing, currentcase.wantCode, rec.Code)
			assert.JSONEq(testing, currentcase.wantJSON, rec.Body.String())
		})
	}
}

func (h *StationHandlerTestSuite) TestGetStationTypes() {
	type tests struct {
		name          string
		reqString     string
		serviceResult model.TypeOfStations
		serviceErr    error
		wantCode      int
		wantJSON      string
	}

	testcase := []tests{
		{
			name:          "get type of stations",
			reqString:     "/pollutant/api/v1/stations/stationtype",
			serviceResult: model.TypeOfStations{"GROUND"},
			wantCode:      http.StatusOK,
			wantJSON:      `["GROUND"]`,
		},
		{name: "get type of stations zero row",
			reqString:     "/pollutant/api/v1/stations/stationtype",
			serviceResult: model.TypeOfStations{},
			wantCode:      http.StatusOK,
			wantJSON:      `[]`,
		},
		{name: "get type of stations fail",
			reqString:  "/pollutant/api/v1/stations/stationtype",
			serviceErr: errors.New("service unavailable"),
			wantCode:   http.StatusInternalServerError,
			wantJSON:   `{"message": "failed to get type of stations"}`,
		},
	}

	for _, currentcase := range testcase {
		h.T().Run(currentcase.name, func(testing *testing.T) {
			req := httptest.NewRequest(http.MethodGet, currentcase.reqString, nil).
				WithContext(h.ctx)
			rec := httptest.NewRecorder()
			echoCtx := echo.New().NewContext(req, rec)

			svc := mocks.NewStationService(testing)
			svc.On("GetStationTypes", req.Context()).Return(currentcase.serviceResult, currentcase.serviceErr).Once()
			hdl := handler.NewStationHandler(svc)

			err := hdl.GetStationTypes(echoCtx)

			assert.NoError(testing, err)
			assert.Equal(testing, currentcase.wantCode, rec.Code)
			assert.JSONEq(testing, currentcase.wantJSON, rec.Body.String())
		})
	}
}
