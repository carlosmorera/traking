import { useCallback, useEffect, useState } from "react";
import { Pressable, SafeAreaView, StyleSheet, Text, View } from "react-native";
import * as Location from "expo-location";
import {
  backgroundTelemetry,
  telemetryQueue,
  telemetrySyncWorker,
  vehicleId
} from "./src/runtime";
import { locationQuality } from "./src/domain/locationQuality";
import { getPreciseLocation } from "./src/services/preciseLocation";

export default function App() {
  const [status, setStatus] = useState("Inicializando");
  const [queued, setQueued] = useState(0);
  const [backgroundEnabled, setBackgroundEnabled] = useState(false);
  const [captureBusy, setCaptureBusy] = useState(false);
  const [backgroundBusy, setBackgroundBusy] = useState(false);

  const observeQueue = useCallback((count: number) => {
    setQueued(count);
    setStatus((current) => {
      if (count === 0 && current.includes("sincronizacion pendiente")) {
        return "Telemetria sincronizada";
      }
      if (count > 0 && current === "Telemetria sincronizada") {
        return `Sincronizando ${count} evento${count === 1 ? "" : "s"} pendiente${count === 1 ? "" : "s"}`;
      }
      return current;
    });
  }, []);

  useEffect(() => {
    let mounted = true;
    const unsubscribe = telemetrySyncWorker.start(observeQueue);
    void backgroundTelemetry.status()
      .then(async (current) => current.captureEnabled
        ? backgroundTelemetry.enable()
        : current)
      .then((current) => {
        if (!mounted) return;
        setBackgroundEnabled(current.captureEnabled);
        setStatus(current.captureEnabled ? "Captura en segundo plano activa" : "Listo");
      })
      .catch((error: unknown) => {
        if (!mounted) return;
        setStatus(error instanceof Error ? error.message : "No fue posible inicializar la captura");
      });
    return () => {
      mounted = false;
      unsubscribe();
    };
  }, [observeQueue]);

  async function capturePoint() {
    if (captureBusy) return;
    setCaptureBusy(true);
    setStatus("Boton recibido · capturando ubicacion");
    try {
      const permission = await Location.requestForegroundPermissionsAsync();
      if (permission.status !== "granted") {
        setStatus("Permiso de ubicacion denegado");
        return;
      }
      let current: Location.LocationObject;
      try {
        current = await getPreciseLocation();
      } catch (error) {
        setStatus(error instanceof Error ? error.message : "No fue posible obtener la ubicacion");
        return;
      }
      setStatus("Ubicacion capturada · guardando punto local");
      await telemetryQueue.enqueue({
        vehicleId,
        occurredAt: new Date(current.timestamp).toISOString(),
        latitude: current.coords.latitude,
        longitude: current.coords.longitude,
        speedKph: Math.max(0, (current.coords.speed ?? 0) * 3.6),
        headingDegrees: Math.max(0, current.coords.heading ?? 0),
        ignitionOn: true,
        source: "driver-mobile",
        metadata: {
          accuracyMeters: String(current.coords.accuracy ?? ""),
          locationQuality: locationQuality(current.coords.accuracy)
        }
      });
      setQueued(await telemetryQueue.countPending());
      setStatus("Punto guardado · sincronizando pendientes");
      await telemetrySyncWorker.flushOnce(observeQueue);
      const pending = await telemetryQueue.countPending();
      setQueued(pending);
      const accuracy = Math.round(current.coords.accuracy ?? 0);
      const quality = locationQuality(current.coords.accuracy);
      const precisionLabel = quality === "precise" ? "precisa" : "aproximada";
      setStatus(pending === 0
        ? `Punto sincronizado · ${precisionLabel} ${accuracy} m`
        : `Punto local · ${precisionLabel} ${accuracy} m · sincronizacion pendiente`);
    } catch (error) {
      setStatus(error instanceof Error ? error.message : "No fue posible guardar la coordenada");
    } finally {
      setCaptureBusy(false);
    }
  }

  async function toggleBackgroundCapture() {
    if (backgroundBusy) return;
    setBackgroundBusy(true);
    setStatus(backgroundEnabled
      ? "Boton recibido · deteniendo captura continua"
      : "Boton recibido · solicitando captura continua");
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
    } finally {
      setBackgroundBusy(false);
    }
  }

  const captureButtonLabel = captureBusy ? "Guardando coordenada..." : "Guardar coordenada";
  const backgroundButtonLabel = backgroundBusy
    ? backgroundEnabled ? "Deteniendo captura..." : "Activando captura..."
    : backgroundEnabled ? "Detener captura continua" : "Activar captura continua";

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
      <Pressable
        accessibilityLabel={captureButtonLabel}
        accessibilityState={{ disabled: captureBusy }}
        disabled={captureBusy}
        style={({ pressed }) => [
          styles.button,
          pressed && styles.pressedButton,
          captureBusy && styles.disabledButton
        ]}
        onPress={capturePoint}
      >
        <Text style={styles.buttonText}>{captureButtonLabel}</Text>
      </Pressable>
      <Pressable
        accessibilityLabel={backgroundButtonLabel}
        accessibilityState={{ disabled: backgroundBusy }}
        disabled={backgroundBusy}
        style={({ pressed }) => [
          styles.button,
          backgroundEnabled && styles.stopButton,
          pressed && styles.pressedButton,
          backgroundBusy && styles.disabledButton
        ]}
        onPress={toggleBackgroundCapture}
      >
        <Text style={styles.buttonText}>{backgroundButtonLabel}</Text>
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
  pressedButton: { opacity: 0.78, transform: [{ scale: 0.98 }] },
  disabledButton: { opacity: 0.62 },
  buttonText: { color: "#ffffff", fontWeight: "800" }
});
