'use client'

import StationTable from "./components/StationTable";
import StationTypeFilter from "./components/StationTypeFilter";
import { Google_Sans } from 'next/font/google'
import useStations from "./hooks/useStations";

const googleSans = Google_Sans({
  subsets: ['thai', 'latin'],
  weight: ['400', '500', '600', '700'],
  display: 'swap',
});

export default function PollutantPage() {
  const { selectedType, setSelectedType, stations, isLoading, stationsError } = useStations()

  return (
    <div className={googleSans.className}>
      <header className="p-3 bg-black text-white text-xl">Pollutant</header>
      <main className="p-5 flex-1 bg-gray-100">
        <div className="px-5 py-7 bg-black rounded-xl shadow-sm">
          <h1 className="text-2xl font-boldc text-white">สถานีตรวจวัดคุณภาพอากาศ</h1>
          <p className="text-md text-gray-300">ดัชนีคุณภาพอากาศ (AQI) รายสถานี</p>
        </div>
        <StationTypeFilter
          selectedType={selectedType}
          onTypeChange={setSelectedType}
        />
        <StationTable stations={stations ?? []} isLoading={isLoading} stationsError={stationsError} />
      </main>
    </div>
  )
}