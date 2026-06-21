"use client";

import { LocateFixed, MapPin } from "lucide-react";
import maplibregl, { GeoJSONSource, LngLatBoundsLike, Map as MapLibreMap } from "maplibre-gl";
import { useEffect, useMemo, useRef } from "react";
import type { TelemetryPoint } from "../lib/types";

const sourceId = "fleet-vehicles";

function toFeatureCollection(vehicles: TelemetryPoint[]): GeoJSON.FeatureCollection<GeoJSON.Point> {
  return {
    type: "FeatureCollection",
    features: vehicles.map((vehicle) => ({
      type: "Feature",
      geometry: { type: "Point", coordinates: [vehicle.longitude, vehicle.latitude] },
      properties: {
        vehicleId: vehicle.vehicleId,
        speedKph: vehicle.speedKph,
        state: vehicle.speedKph <= 1 ? "idle" : "moving"
      }
    }))
  };
}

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

export function FleetMap({ vehicles }: { vehicles: TelemetryPoint[] }) {
  const containerRef = useRef<HTMLDivElement>(null);
  const mapRef = useRef<MapLibreMap | null>(null);
  const fittedRef = useRef(false);
  const collection = useMemo(() => toFeatureCollection(vehicles), [vehicles]);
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
          "circle-color": ["case", ["==", ["get", "state"], "idle"], "#b42318", "#2563eb"],
          "circle-stroke-width": 2,
          "circle-stroke-color": "#ffffff"
        }
      });
      map.on("click", "fleet-points", (event) => {
        const feature = event.features?.[0];
        const coordinates = feature?.geometry.type === "Point" ? feature.geometry.coordinates : null;
        if (!feature || !coordinates) return;
        const vehicleId = String(feature.properties?.vehicleId ?? "");
        const speedKph = Number(feature.properties?.speedKph ?? 0);
        const content = document.createElement("div");
        const identifier = document.createElement("strong");
        const speed = document.createElement("span");
        identifier.textContent = vehicleId;
        speed.textContent = `${speedKph.toFixed(1)} km/h`;
        content.append(identifier, speed);
        new maplibregl.Popup({ closeButton: false, offset: 10 })
          .setLngLat([coordinates[0], coordinates[1]])
          .setDOMContent(content)
          .addTo(map);
      });
      map.on("mouseenter", "fleet-points", () => { map.getCanvas().style.cursor = "pointer"; });
      map.on("mouseleave", "fleet-points", () => { map.getCanvas().style.cursor = ""; });
      if (vehiclesRef.current.length > 0) {
        fitFleet();
        fittedRef.current = true;
      }
    });

    return () => {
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

  return (
    <section className="panel map-panel">
      <div className="section-title map-title">
        <div><MapPin size={18} aria-hidden /><h2>Mapa operativo</h2></div>
        <button className="icon-button" type="button" onClick={fitFleet} aria-label="Reencuadrar flota" title="Reencuadrar flota">
          <LocateFixed size={17} aria-hidden />
        </button>
      </div>
      <div ref={containerRef} className="map-surface" aria-label="Mapa geográfico de la flota" />
    </section>
  );
}
