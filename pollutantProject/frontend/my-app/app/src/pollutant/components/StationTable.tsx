'use client'
import { Station } from "../../service/pollutant/pollutant.model"
import StationDetails from "./StationsDetails";
import { Fragment, useState } from "react";

type StationTableProps = {
  stations: Station[];
  isLoading: boolean;
  stationsError: string;
};

export default function StationTable(stations: StationTableProps) {
  const [openStaionId, setOpenStationId] = useState<string | null>(null);

  return (
    <section className="mt-5">
      <h2 className="mb-3">รายการสถานี</h2>
      <div className="overflow-x-auto rounded-xl bg-white shadow-sm border border-gray-300">
        <table className="w-full min-w-180 table-fixed text-left text-sm">
          <thead className="border-b border-gray-100 bg-black text-lg text-white">
            <tr>
              <th scope="col" className="w-[45%] p-5">สถานี</th>
              <th scope="col" className="w-[20%] p-5">ประเภทสถานี</th>
              <th scope="col" className="w-[15%] p-5">ดัชนี AQI</th>
              <th scope="col" className="w-[20%] p-5">รายละเอียด</th>
            </tr>
          </thead>
          <tbody>
            {stations.isLoading && (
              <tr>
                <td colSpan={4} className="p-5">
                  <p role="status">กำลังโหลดสถานี...</p>
                </td>
              </tr>
            )}

            {!stations.isLoading && stations.stationsError && (
              <tr>
                <td colSpan={4} className="p-5">
                  <p role="alert" className="text-red-600">{stations.stationsError}</p>
                </td>
              </tr>
            )}
            {stations.stations.map((station) => {
              const isOpen = openStaionId === station.stationID
              return (
                <Fragment key={station.stationID}>
                  <tr className="border-t border-gray-400">
                    <td scope="col" className="p-5">
                      <h1 className="font-bold text-2xl">{station.nameTH}</h1>
                      <p className="text-xl">{station.areaTH}</p>
                    </td >
                    <td scope="col" className="p-5 text-lg">{station.stationType}</td>
                    <td scope="col" className="p-5 text-lg">{station.AQILast.AQI.aqi}</td>
                    <td scope="col" className="p-5">
                      <button className="border px-4 py-2 rounded-2xl border-gray-400 text-lg"
                        type="button"
                        onClick={() => setOpenStationId(isOpen ? null : station.stationID)}>
                        {isOpen ? "ปิดรายละเอียด" : "ดูรายละเอียด"} </button>
                    </td>
                  </tr>
                  {isOpen && (
                    <tr>
                      <td colSpan={4}>
                        <StationDetails AQILast={station.AQILast} />
                      </td>
                    </tr>
                  )}
                </Fragment>
              );
            })}
          </tbody>
        </table>
      </div>
    </section>
  )
}