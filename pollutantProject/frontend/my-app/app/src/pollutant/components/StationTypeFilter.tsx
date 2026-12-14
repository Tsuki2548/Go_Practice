import useStationType from "../hooks/useStationTypes";

type StationTypeFilterProps = {
  selectedType: string;
  onTypeChange: (value: string) => void
}

export default function StationTypeFilter({ selectedType, onTypeChange }: StationTypeFilterProps) {
  const { stationType, isLoading, typeError } = useStationType();

  return (
    <div className="mt-5 flex flex-col gap-2">
      <label htmlFor="station-type" className="text-md font-bold">ประเภทสถานี</label>
      <select
        id="station-type"
        className="w-64 p-2.5 bg-white border border-gray-300 rounded-lg text-md"
        value={selectedType}
        disabled={isLoading}
        onChange={(event) => {
          onTypeChange(event.currentTarget.value)
        }}
      >
        <option value="">
          {isLoading ? "กำลังโหลดประเภทสถานี..." : "ทุกประเภท"}
        </option>

        {stationType.map((type) => (
          <option key={type} value={type}>{type}</option>
        ))}
      </select>
      {!isLoading && typeError && (
        <p role="alert" className="text-sm text-red-600">
          {typeError}
        </p>
      )}
    </div>
  )
}