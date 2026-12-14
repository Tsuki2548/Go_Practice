'use client'

import { useEffect, useState } from "react"
import { Station } from "../../service/pollutant/pollutant.model"
import { getStations, getStationsByType } from "../../service/pollutant/pollutant.service"

export default function useStations() {
  const [selectedType, setSelectedType] = useState('')
  const [stations, setStations] = useState<Station[] | null>(null)
  const [isLoading, setIsLoading] = useState(true)
  const [stationsError, setStationsError] = useState('')

  useEffect(() => {
    const controller = new AbortController()
    const request = selectedType === ''

      ? getStations(controller.signal)
      : getStationsByType(selectedType, controller.signal)

    request
      .then((data) => {
        if (!controller.signal.aborted) setStations(data)
      })
      .catch(() => {
        if (!controller.signal.aborted) {
          setStationsError('โหลดสถานีไม่สำเร็จ')
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setIsLoading(false);
        }
      });

    return () => controller.abort()
  }, [selectedType])

  return {
    selectedType,
    setSelectedType,
    stations,
    isLoading,
    stationsError
  };
}