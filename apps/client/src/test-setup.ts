import "@testing-library/jest-dom/vitest";
import { cleanup } from "@testing-library/react";
import { afterEach } from "vitest";

// jsdom's AbortSignal is not Node's, so Node's Request rejects it when React Router navigates.
// Tests do not abort requests, so drop the signal.
const NodeRequest = globalThis.Request;
globalThis.Request = class extends NodeRequest {
  constructor(input: RequestInfo | URL, init?: RequestInit) {
    if (init?.signal) {
      const rest = { ...init, signal: undefined };
      super(input, rest);
    } else {
      super(input, init);
    }
  }
};

// Vitest globals are off, so Testing Library does not clean up on its own.
afterEach(cleanup);
