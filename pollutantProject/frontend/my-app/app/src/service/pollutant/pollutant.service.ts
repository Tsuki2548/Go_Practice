import type { Station, AQILast, AQI, StationType } from "./pollutant.model";

const stationsPath = '/api/pollutant/stations'
export async function requestStations(path: string, signal?: AbortSignal): Promise<Station[]> {
  const response = await fetch(path, { signal })
  if (!response.ok) throw new Error(`HTTP ${response.status}`)

  return response.json()
}

export async function requestStationType(signal?: AbortSignal): Promise<StationType[]> {
  const response = await fetch(`${stationsPath}/stationstype`, { signal })
  if (!response.ok) throw new Error(`HTTP ${response.status}`)

  return response.json()
}

export function getStations(signal?: AbortSignal): Promise<Station[]> {
  return requestStations(stationsPath, signal)
} 

export function getStationsByType(stationType: string, signal?: AbortSignal): Promise<Station[]> {
  const query = new URLSearchParams({type: stationType})
  return requestStations(`${stationsPath}/type?${query}`,signal)
}
