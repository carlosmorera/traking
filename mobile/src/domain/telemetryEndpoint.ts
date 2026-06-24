export function telemetryApiURLsFromEnvironment(
  primary?: string,
  candidates?: string
): string[] {
  return normalizeTelemetryApiURLs([
    ...(candidates ?? "").split(","),
    primary
  ]);
}

export function normalizeTelemetryApiURLs(values: Array<string | undefined>): string[] {
  const seen = new Set<string>();
  const urls: string[] = [];

  for (const value of values) {
    const normalized = normalizeTelemetryApiURL(value);
    if (!normalized || seen.has(normalized)) continue;
    seen.add(normalized);
    urls.push(normalized);
  }

  return urls.length > 0 ? urls : ["http://localhost:8080"];
}

export function orderedTelemetryApiURLs(
  urls: string[],
  preferred?: string
): string[] {
  if (!preferred || !urls.includes(preferred)) return urls;
  return [
    preferred,
    ...urls.filter((url) => url !== preferred)
  ];
}

function normalizeTelemetryApiURL(value?: string): string | undefined {
  const trimmed = value?.trim();
  if (!trimmed) return undefined;
  return trimmed.replace(/\/+$/, "");
}
