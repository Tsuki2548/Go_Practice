package model

import "encoding/json"

type PollutantAir4thai struct {
	ColorID string `json:"color_id"`
	Aqi     string `json:"aqi"`
	Value   string `json:"value"`
}

type Aqi struct {
	ColorID string `json:"color_id"`
	Aqi     string `json:"aqi"`
	Param   string `json:"param"`
}

type AQILastAir4thai struct {
	Date string            `json:"date"`
	Time string            `json:"time"`
	PM25 PollutantAir4thai `json:"PM25"`
	PM10 PollutantAir4thai `json:"PM10"`
	O3   PollutantAir4thai `json:"O3"`
	CO   PollutantAir4thai `json:"CO"`
	NO2  PollutantAir4thai `json:"NO2"`
	SO2  PollutantAir4thai `json:"SO2"`
	AQI  Aqi               `json:"AQI"`
}

type StationAir4thai struct {
	StationID   string            `json:"stationID"`
	NameTH      string            `json:"nameTH"`
	NameEN      string            `json:"nameEN"`
	AreaTH      string            `json:"areaTH"`
	AreaEN      string            `json:"areaEN"`
	StationType string            `json:"stationType"`
	Latitude    string            `json:"lat"`
	Longitude   string            `json:"long"`
	Forecast    []json.RawMessage `json:"forecast"`
	AQILast     AQILastAir4thai   `json:"AQILast"`
}

type StationsAir4thai struct {
	Stations []StationAir4thai `json:"stations"`
}
