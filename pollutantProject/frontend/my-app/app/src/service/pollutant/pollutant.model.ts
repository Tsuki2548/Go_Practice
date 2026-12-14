export type Station = {
  stationID: string;
  nameTH: string;
  areaTH: string;
  stationType: StationType;
  AQILast: AQILast;
};

export type AQILast = {
  date: string;
  AQI: Aqi;
  PM25: AQI;
  PM10: AQI;
  O3: AQI;
  CO: AQI;
  NO2: AQI;
  SO2: AQI;
};

export type AQI = {
  aqi: string;
  value: string;
};

export type Aqi = {
  aqi: string;
  param: string
}

export type StationType = string;