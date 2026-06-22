import { useEffect, useState } from "react";
import { Pressable, SafeAreaView, StyleSheet, Text, View } from "react-native";
import * as Location from "expo-location";
import {
  backgroundTelemetry,
  telemetryQueue,
  telemetrySyncWorker,
  vehicleId
} from "./src/runtime";

export default function App() {
  const [status, setStatus] = useState("Inicializando");
  const [queued, setQueued] = useState(0);
  const [backgroundEnabled, setBackgroundEnabled] = useState(false);

  useEffect(() => {
    const unsubscribe = telemetrySyncWorker.start((count) => setQueued(count));
    void backgroundTelemetry.status().then((current) => {
      setBackgroundEnabled(current.captureEnabled);
    });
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
    await telemetryQueue.enqueue({
      vehicleId,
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

  async function toggleBackgroundCapture() {
    setStatus(backgroundEnabled ? "Deteniendo captura en segundo plano" : "Solicitando permisos");
    try {
      const next = backgroundEnabled
        ? await backgroundTelemetry.disable()
        : await backgroundTelemetry.enable();
      setBackgroundEnabled(next.captureEnabled);
      setStatus(next.captureEnabled
        ? "Captura en segundo plano activa"
        : "Captura en segundo plano detenida");
    } catch (error) {
      setStatus(error instanceof Error ? error.message : "No fue posible cambiar la captura");
    }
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
      <Pressable
        style={[styles.button, backgroundEnabled && styles.stopButton]}
        onPress={toggleBackgroundCapture}
      >
        <Text style={styles.buttonText}>
          {backgroundEnabled ? "Detener captura continua" : "Activar captura continua"}
        </Text>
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
  stopButton: { backgroundColor: "#b91c1c" },
  buttonText: { color: "#ffffff", fontWeight: "800" }
});
