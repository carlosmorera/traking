export type LocationQuality = "precise" | "approximate" | "unusable";

const TARGET_ACCURACY_METERS = 25;
const MAX_DELIVERABLE_ACCURACY_METERS = 100;

export function locationQuality(accuracyMeters: number | null): LocationQuality {
  if (accuracyMeters != null && accuracyMeters <= TARGET_ACCURACY_METERS) {
    return "precise";
  }
  if (accuracyMeters != null && accuracyMeters <= MAX_DELIVERABLE_ACCURACY_METERS) {
    return "approximate";
  }
  return "unusable";
}
