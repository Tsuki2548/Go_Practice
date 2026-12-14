'use client'

import { useEffect, useState } from "react";
import { StationType } from "../../service/pollutant/pollutant.model";
import { requestStationType } from "../../service/pollutant/pollutant.service";

export default function useStationType() {
  const [stationType, setStationType] = useState<StationType[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [typeError, setTypeError] = useState('')


  useEffect(() => {
    const controller = new AbortController()

    requestStationType(controller.signal)
      .then((data) => {
        if (!controller.signal.aborted) {
          setStationType(data);
        }
      })
      .catch(() => {
        if (!controller.signal.aborted) {
          setTypeError('โหลดประเภทสถานีไม่สำเร็จ');
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setIsLoading(false);
        }
      });

    return () => controller.abort();
  }, []);

  return {
    stationType,
    isLoading,
    typeError,
  };
}
