"use client";

import { LocateFixed, MapPin } from "lucide-react";
import maplibregl, { GeoJSONSource, LngLatBoundsLike, Map as MapLibreMap } from "maplibre-gl";
import { useEffect, useMemo, useRef } from "react";
import { buildFleetFeatureCollection, featureForVehicle } from "../lib/fleetMap";
import type { TelemetryPoint } from "../lib/types";

const sourceId = "fleet-vehicles";

function boundsFor(vehicles: TelemetryPoint[]): LngLatBoundsLike | null {
  if (vehicles.length === 0) return null;
  let minLongitude = vehicles[0].longitude;
  let maxLongitude = vehicles[0].longitude;
  let minLatitude = vehicles[0].latitude;
  let maxLatitude = vehicles[0].latitude;
  for (const vehicle of vehicles.slice(1)) {
    minLongitude = Math.min(minLongitude, vehicle.longitude);
    maxLongitude = Math.max(maxLongitude, vehicle.longitude);
    minLatitude = Math.min(minLatitude, vehicle.latitude);
    maxLatitude = Math.max(maxLatitude, vehicle.latitude);
  }
  return [[minLongitude, minLatitude], [maxLongitude, maxLatitude]];
}

type FleetMapProps = {
  vehicles: TelemetryPoint[];
  selectedVehicleId?: string;
  onSelectVehicle: (vehicleId: string) => void;
};

export function FleetMap({
  vehicles,
  selectedVehicleId,
  onSelectVehicle
}: FleetMapProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const mapRef = useRef<MapLibreMap | null>(null);
  const popupRef = useRef<maplibregl.Popup | null>(null);
  const fittedRef = useRef(false);
  const collection = useMemo(
    () => buildFleetFeatureCollection(vehicles, selectedVehicleId),
    [vehicles, selectedVehicleId]
  );
  const collectionRef = useRef(collection);
  const vehiclesRef = useRef(vehicles);
  collectionRef.current = collection;
  vehiclesRef.current = vehicles;

  function fitFleet() {
    const bounds = boundsFor(vehiclesRef.current);
    if (!mapRef.current || !bounds) return;
    mapRef.current.fitBounds(bounds, { padding: 48, maxZoom: 14, duration: 500 });
  }

  useEffect(() => {
    if (!containerRef.current || mapRef.current) return;
    const map = new maplibregl.Map({
      container: containerRef.current,
      center: [-74.08, 4.65],
      zoom: 10,
      attributionControl: false,
      style: {
        version: 8,
        sources: {
          osm: {
            type: "raster",
            tiles: ["https://tile.openstreetmap.org/{z}/{x}/{y}.png"],
            tileSize: 256,
            attribution: "&copy; OpenStreetMap contributors"
          }
        },
        layers: [{ id: "osm", type: "raster", source: "osm" }]
      }
    });
    mapRef.current = map;
    map.addControl(new maplibregl.NavigationControl({ showCompass: false }), "top-right");
    map.addControl(new maplibregl.AttributionControl({ compact: true }), "bottom-right");
    map.on("load", () => {
      map.addSource(sourceId, { type: "geojson", data: collectionRef.current });
      map.addLayer({
        id: "fleet-points",
        type: "circle",
        source: sourceId,
        paint: {
          "circle-radius": ["case", ["==", ["get", "state"], "idle"], 7, 6],
          "circle-color": [
            "case",
            ["==", ["get", "selected"], true], "#f59e0b",
            ["==", ["get", "state"], "idle"], "#b42318",
            "#2563eb"
          ],
          "circle-stroke-width": ["case", ["==", ["get", "selected"], true], 5, 2],
          "circle-stroke-color": ["case", ["==", ["get", "selected"], true], "#111827", "#ffffff"]
        }
      });
      map.on("click", "fleet-points", (event) => {
        const feature = event.features?.[0];
        const coordinates = feature?.geometry.type === "Point" ? feature.geometry.coordinates : null;
        if (!feature || !coordinates) return;
        const vehicleId = String(feature.properties?.vehicleId ?? "");
        onSelectVehicle(vehicleId);
      });
      map.on("mouseenter", "fleet-points", () => { map.getCanvas().style.cursor = "pointer"; });
      map.on("mouseleave", "fleet-points", () => { map.getCanvas().style.cursor = ""; });
      if (vehiclesRef.current.length > 0) {
        fitFleet();
        fittedRef.current = true;
      }
    });

    return () => {
      popupRef.current?.remove();
      map.remove();
      mapRef.current = null;
      fittedRef.current = false;
    };
  }, []);

  useEffect(() => {
    const map = mapRef.current;
    if (!map?.isStyleLoaded()) return;
    (map.getSource(sourceId) as GeoJSONSource | undefined)?.setData(collection);
    if (!fittedRef.current && vehicles.length > 0) {
      fitFleet();
      fittedRef.current = true;
    }
  }, [collection, vehicles]);

  useEffect(() => {
    const map = mapRef.current;
    if (!map?.isStyleLoaded() || !selectedVehicleId) {
      popupRef.current?.remove();
      popupRef.current = null;
      return;
    }
    const feature = featureForVehicle(collection, selectedVehicleId);
    const vehicle = vehicles.find((item) => item.vehicleId === selectedVehicleId);
    if (!feature || !vehicle) return;
    const [longitude, latitude] = feature.geometry.coordinates;
    const content = document.createElement("div");
    const identifier = document.createElement("strong");
    const speed = document.createElement("span");
    const coordinates = document.createElement("span");
    identifier.textContent = vehicle.vehicleId;
    speed.textContent = `${vehicle.speedKph.toFixed(1)} km/h`;
    coordinates.textContent = `${vehicle.latitude.toFixed(6)}, ${vehicle.longitude.toFixed(6)}`;
    content.append(identifier, speed, coordinates);
    popupRef.current?.remove();
    popupRef.current = new maplibregl.Popup({ closeButton: false, offset: 14 })
      .setLngLat([longitude, latitude])
      .setDOMContent(content)
      .addTo(map);
    map.easeTo({ center: [longitude, latitude], zoom: Math.max(map.getZoom(), 15), duration: 500 });
  }, [collection, selectedVehicleId, vehicles]);

  return (
    <section className="panel map-panel">
      <div className="section-title map-title">
        <div><MapPin size={18} aria-hidden /><h2>Mapa operativo</h2></div>
        <button className="icon-button" type="button" onClick={fitFleet} aria-label="Reencuadrar flota" title="Reencuadrar flota">
          <LocateFixed size={17} aria-hidden />
        </button>
      </div>
      {selectedVehicleId ? (
        <p className="map-selection">Vehículo seleccionado: <strong>{selectedVehicleId}</strong></p>
      ) : (
        <p className="map-selection">{vehicles.length} vehículos en mapa</p>
      )}
      <div ref={containerRef} className="map-surface" aria-label="Mapa geográfico de la flota" />
    </section>
  );
}
