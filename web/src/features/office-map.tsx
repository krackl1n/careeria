"use client";
import { useEffect, useRef, useState } from "react";
import L from "leaflet";
import "leaflet/dist/leaflet.css";

export default function OfficeMap({
  lat,
  lon,
  exact,
}: {
  lat: number;
  lon: number;
  exact: boolean;
}) {
  const ref = useRef<HTMLDivElement>(null);
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    const node = ref.current!;
    const map = L.map(node, { scrollWheelZoom: false }).setView(
      [lat, lon],
      exact ? 16 : 11,
    );
    const tiles = L.tileLayer(
      "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
      {
        maxZoom: 19,
        attribution:
          '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>',
      },
    );
    tiles.on("load", () =>
      setFailed(!node.querySelector(".leaflet-tile-loaded")),
    );
    tiles.addTo(map);
    if (exact)
      L.circleMarker([lat, lon], {
        radius: 10,
        color: "white",
        weight: 3,
        fillOpacity: 1,
        fillColor: "#245eff",
      }).addTo(map);
    const observer = new ResizeObserver(() => map.invalidateSize());
    observer.observe(node);
    return () => {
      observer.disconnect();
      map.remove();
    };
  }, [lat, lon, exact]);
  return (
    <>
      <div
        role="region"
        aria-label="Карта места работы"
        ref={ref}
        className="isolate h-72 w-full rounded-lg border"
      />
      {failed && (
        <p role="status">
          Не удалось загрузить карту. Откройте место в Яндекс Картах.
        </p>
      )}
    </>
  );
}
