import { useEffect, useState } from "react";
import { Pressable, SafeAreaView, StyleSheet, Text, View } from "react-native";
import * as Location from "expo-location";
import { database } from "./src/db/database";
import { TelemetrySyncWorker } from "./src/services/syncWorker";
import {
  StableEventIdGenerator,
  WatermelonDeviceIdentity
} from "./src/adapters/deviceIdentity";
import { WatermelonTelemetryQueue } from "./src/adapters/telemetryQueue";
import {
  FetchTelemetryTransport,
  NetInfoConnectivity
} from "./src/adapters/telemetryTransport";

const apiURL = process.env.EXPO_PUBLIC_TELEMETRY_API_URL ?? "http://localhost:8080";
const identity = new WatermelonDeviceIdentity(database);
const queue = new WatermelonTelemetryQueue(database, identity, new StableEventIdGenerator());
const worker = new TelemetrySyncWorker(
  queue,
  new FetchTelemetryTransport(apiURL),
  new NetInfoConnectivity()
);

export default function App() {
  const [status, setStatus] = useState("Inicializando");
  const [queued, setQueued] = useState(0);

  useEffect(() => {
    const unsubscribe = worker.start((count) => setQueued(count));
    return unsubscribe;
  }, []);

  async function capturePoint() {
    setStatus("Capturando ubicacion");
    const permission = await Location.requestForegroundPermissionsAsync();
    if (permission.status !== "granted") {
      setStatus("Permiso de ubicacion denegado");
      return;
    }
    const current = await Location.getCurrentPositionAsync({ accuracy: Location.Accuracy.Balanced });
    await queue.enqueue({
      vehicleId: "driver-device",
      occurredAt: new Date(current.timestamp).toISOString(),
      latitude: current.coords.latitude,
      longitude: current.coords.longitude,
      speedKph: Math.max(0, (current.coords.speed ?? 0) * 3.6),
      headingDegrees: Math.max(0, current.coords.heading ?? 0),
      ignitionOn: true,
      source: "driver-mobile",
      metadata: { accuracyMeters: String(current.coords.accuracy ?? "") }
    });
    setStatus("Punto guardado localmente");
  }

  return (
    <SafeAreaView style={styles.screen}>
      <View style={styles.header}>
        <Text style={styles.brand}>Fleet Driver</Text>
        <Text style={styles.title}>Captura offline-first</Text>
      </View>
      <View style={styles.panel}>
        <Text style={styles.label}>Estado</Text>
        <Text style={styles.value}>{status}</Text>
        <Text style={styles.label}>Pendientes por sincronizar</Text>
        <Text style={styles.value}>{queued}</Text>
      </View>
      <Pressable style={styles.button} onPress={capturePoint}>
        <Text style={styles.buttonText}>Guardar coordenada</Text>
      </Pressable>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1, padding: 20, backgroundColor: "#f4f7f8", gap: 16 },
  header: { gap: 4, marginTop: 16 },
  brand: { color: "#0f766e", fontWeight: "700" },
  title: { color: "#182026", fontSize: 30, fontWeight: "800" },
  panel: { backgroundColor: "#ffffff", borderRadius: 8, padding: 16, gap: 8 },
  label: { color: "#66737d", fontSize: 13 },
  value: { color: "#182026", fontSize: 22, fontWeight: "700" },
  button: { minHeight: 52, borderRadius: 8, backgroundColor: "#2563eb", alignItems: "center", justifyContent: "center" },
  buttonText: { color: "#ffffff", fontWeight: "800" }
});
