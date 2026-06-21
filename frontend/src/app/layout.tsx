import type { Metadata } from "next";
import "./styles.css";
import "maplibre-gl/dist/maplibre-gl.css";

export const metadata: Metadata = {
  title: "Fleet Monitoring Portal",
  description: "Portal corporativo de monitoreo de flotas en tiempo real"
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="es">
      <body>{children}</body>
    </html>
  );
}
