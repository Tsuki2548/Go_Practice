import { AQILast } from "../../service/pollutant/pollutant.model";

type AQILastProps = {
  AQILast: AQILast;
};

export default function StationDetails({ AQILast }: AQILastProps) {
  const cards = [
    { label: "ฝุ่น PM2.5", value: AQILast.PM25.value + " µg/m³", aqi: "ค่าดัชนี " + AQILast.PM25.aqi },
    { label: "ฝุ่น PM10", value: AQILast.PM10.value + " µg/m³", aqi: "ค่าดัชนี " + AQILast.PM10.aqi },
    { label: "ก๊าซ O3", value: AQILast.O3.value + " ppm", aqi: "ค่าดัชนี " + AQILast.O3.aqi },
    { label: "ก๊าซ CO", value: AQILast.CO.value + " ppm", aqi: "ค่าดัชนี " + AQILast.CO.aqi },
    { label: "ก๊าซ NO2", value: AQILast.NO2.value + " ppb", aqi: "ค่าดัชนี " + AQILast.NO2.aqi },
    { label: "ก๊าซ SO2", value: AQILast.SO2.value + " ppb", aqi: "ค่าดัชนี " + AQILast.SO2.aqi },
  ]

  return (
    <>
      <div className="bg-gray-100 p-4">
        <p className="ml-1 text-xl">{AQILast.date}</p>
        <div className="grid grid-cols-3 gap-4 mt-4">
          {cards.map(({ label, value, aqi }) => (
            <div key={label} className="grid h-32 w-full rounded-2xl bg-white p-3">
              <p className="text-xl">{label}</p>
              <p className="text-lg">{value}</p>
              <p className="text-lg">{aqi}</p>
            </div>
          ))}
        </div>
      </div>
    </>
  )
}