import { describe, expect, it } from "vitest";
import { ApiError, qs } from "./api";

describe("qs", () => {
  it("returns empty string for no params", () => {
    expect(qs({})).toBe("");
    expect(qs({ a: undefined, b: null, c: "" })).toBe("");
  });

  it("encodes defined params only", () => {
    expect(qs({ from: "2025-11-01", to: "2025-11-30" })).toBe(
      "?from=2025-11-01&to=2025-11-30",
    );
  });

  it("keeps numbers and drops undefined", () => {
    expect(qs({ page: 2, page_size: 50, state: undefined })).toBe(
      "?page=2&page_size=50",
    );
  });

  it("encodes special characters", () => {
    // URLSearchParams encodes space as '+' and '/' as %2F
    expect(qs({ repo: "acme/api v2" })).toBe("?repo=acme%2Fapi+v2");
  });
});

describe("ApiError", () => {
  it("carries code, message and status", () => {
    const e = new ApiError("not_found", "missing", 404);
    expect(e.code).toBe("not_found");
    expect(e.message).toBe("missing");
    expect(e.status).toBe(404);
    expect(e).toBeInstanceOf(Error);
  });
});
