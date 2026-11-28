import { describe, expect, it } from "vitest";
import { formatRupiah, timeAgo } from "./format";

describe("formatRupiah", () => {
  it("formats with dot thousand separators", () => {
    expect(formatRupiah(0)).toBe("Rp 0");
    expect(formatRupiah(999)).toBe("Rp 999");
    expect(formatRupiah(85000)).toBe("Rp 85.000");
    expect(formatRupiah(1250000)).toBe("Rp 1.250.000");
  });

  it("handles negative amounts", () => {
    expect(formatRupiah(-5000)).toBe("-Rp 5.000");
  });
});

describe("timeAgo", () => {
  const now = new Date("2026-11-28T12:00:00Z");

  it("returns Never for null", () => {
    expect(timeAgo(null, now)).toBe("Never");
  });

  it("returns just now for under a minute and for future times", () => {
    expect(timeAgo("2026-11-28T11:59:30Z", now)).toBe("just now");
    expect(timeAgo("2026-11-28T13:00:00Z", now)).toBe("just now");
  });

  it("formats minutes, hours, days, months, years", () => {
    expect(timeAgo("2026-11-28T11:55:00Z", now)).toBe("5m ago");
    expect(timeAgo("2026-11-28T10:00:00Z", now)).toBe("2h ago");
    expect(timeAgo("2026-11-25T12:00:00Z", now)).toBe("3d ago");
    expect(timeAgo("2026-10-14T12:00:00Z", now)).toBe("1mo ago");
    expect(timeAgo("2025-10-24T12:00:00Z", now)).toBe("1y ago");
  });

  it("returns a dash for invalid dates", () => {
    expect(timeAgo("not-a-date", now)).toBe("-");
  });
});
