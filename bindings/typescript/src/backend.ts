// Node backend selection: the napi addon, else the wasm-node build. Browsers
// and Workers never load this module: the package's `browser` and `workerd`
// conditions take every entry into dist/browser or dist/workerd, whose
// backend.js is backend.browser.ts or backend.workerd.ts. All throw on reject.
import { join } from "node:path";
import { loadNativeAddon } from "./native-addon";

export interface ScalarBackend {
  uuidToHyphenated(value: string): string;
  uuidFromBytes(value: Uint8Array): string;
  parse(scalar: string, value: string): string;
  normalize(scalar: string, value: string): string;
  validate(scalar: string, value: string): void;
  // The value's amount in the scalar's base unit, as a decimal integer
  // string. Throws on reject, and for a scalar without a magnitude.
  magnitude(scalar: string, value: string): string;
  // The value's parts, as a JSON object string. Throws on reject, and for a
  // scalar without parts.
  parts(scalar: string, value: string): string;
  // Lenient ("flag, don't block") coercion: a JSON document string in, the
  // serialized LenientCoerceResult JSON
  // ({"value":<json|null>,"error":<{kind,message}|null>}) out. Throws only on an
  // unknown scalar name or unparseable jsonIn; a captured coercion failure rides in the
  // result's error.
  coerceLenient(scalar: string, jsonIn: string): string;
}

// The wasm bundle lives beside this package, not beside whatever file this
// module was bundled into. A bundler that inlines this module carries the
// relative path along, so the package-relative path is tried first and the
// package name second: the name resolves through node_modules from wherever
// the bundle runs, which any consumer that installs or links superscalar can
// satisfy. When both fail, the error names both: the relative miss is expected
// for a bundled copy, and only the package error says why the fallback failed.
function loadBundle(relativeEntry: string, packageEntry: string): unknown {
  try {
    return require(relativeEntry);
  } catch (relativeError) {
    try {
      return require(packageEntry);
    } catch (packageError) {
      throw new Error(
        `${errorMessage(relativeError)}; package fallback ${packageEntry}: ${errorMessage(packageError)}`,
      );
    }
  }
}

function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}

// dist/backend.js -> ../native holds the locally built addon in a checkout;
// a published install resolves @superscalar/<triple> instead.
export function napiBackend(): ScalarBackend {
  return loadNativeAddon<ScalarBackend>(require, join(__dirname, "..", "native"));
}

export function wasmBackend(): ScalarBackend {
  const wasm = loadBundle(
    "../wasm-node/superscalar_wasm.js",
    "superscalar/wasm-node/superscalar_wasm.js",
  ) as WasmExports;
  return wrapWasm(wasm);
}

export interface WasmExports {
  scalar_uuid_to_hyphenated(value: string): string;
  scalar_uuid_from_bytes(value: Uint8Array): string;
  scalar_parse(scalar: string, value: string): string;
  scalar_normalize(scalar: string, value: string): string;
  scalar_validate(scalar: string, value: string): void;
  scalar_magnitude(scalar: string, value: string): string;
  scalar_parts(scalar: string, value: string): string;
  scalar_coerce_lenient(scalar: string, jsonIn: string): string;
}

export function wrapWasm(wasm: WasmExports): ScalarBackend {
  return {
    uuidToHyphenated: (value) => wasm.scalar_uuid_to_hyphenated(value),
    uuidFromBytes: (value) => wasm.scalar_uuid_from_bytes(value),
    parse: (scalar: string, value: string): string => wasm.scalar_parse(scalar, value),
    normalize: (scalar: string, value: string): string => wasm.scalar_normalize(scalar, value),
    validate: (scalar: string, value: string): void => {
      wasm.scalar_validate(scalar, value);
    },
    magnitude: (scalar: string, value: string): string => wasm.scalar_magnitude(scalar, value),
    parts: (scalar: string, value: string): string => wasm.scalar_parts(scalar, value),
    coerceLenient: (scalar: string, jsonIn: string): string => wasm.scalar_coerce_lenient(scalar, jsonIn),
  };
}

// Tries each loader in order and returns the first backend that loads. The
// failure names every attempt, because "no addon" alone hides which host,
// bundle, or package layout was wrong.
export function firstAvailableBackend(loaders: ReadonlyArray<() => ScalarBackend>): ScalarBackend {
  const failures: string[] = [];
  for (const load of loaders) {
    try {
      return load();
    } catch (error) {
      failures.push(errorMessage(error));
    }
  }
  throw new Error(`superscalar: no scalar backend could be loaded: ${failures.join("; ")}`);
}

let cached: ScalarBackend | null = null;

// The native addon when this host has one installed, else the wasm-node bundle
// the main package ships; the two cores pass the same conformance corpus. The
// wasm build is the fallback for a host without a prebuilt addon for its
// platform (a musl Linux, say) and for a bundle that resolves the package but
// not an addon.
export function loadBackend(): ScalarBackend {
  if (cached === null) {
    cached = firstAvailableBackend([napiBackend, wasmBackend]);
  }
  return cached;
}

export const backend: ScalarBackend = loadBackend();
