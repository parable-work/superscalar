// Compile against the declarations a package consumer actually imports.
import {
  type FileSizeBytes,
  type TemporalMilliseconds,
  normalizeFileSizeBytes,
  normalizeTemporalMillisecondsStrict,
  parseFileSizeBytesStrict,
  parseTemporalMilliseconds,
} from "../dist/index";

const duration: TemporalMilliseconds = normalizeTemporalMillisecondsStrict("12");
const bytes: FileSizeBytes = parseFileSizeBytesStrict("12");
const raw: number = duration;
const roundTrip: TemporalMilliseconds | null = parseTemporalMilliseconds(raw);
const normalized: FileSizeBytes | null = normalizeFileSizeBytes(bytes);
const canonical: number & { readonly __brand: "Temporal.Milliseconds" } = duration;

// @ts-expect-error Elapsed time and byte counts are different units.
const wrong: FileSizeBytes = duration;
// @ts-expect-error A number must pass through a parser before it carries a unit.
const unvalidated: TemporalMilliseconds = 12;
// @ts-expect-error The nullable parser preserves the same distinction.
const swapped: TemporalMilliseconds | null = normalized;
