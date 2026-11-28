import { describe, expect, it } from "vitest";
import { MAX_QTY, parseQty } from "./stockValidation";

describe("parseQty", () => {
  it("menerima integer positif", () => {
    expect(parseQty("5")).toEqual({ ok: true, value: 5 });
    expect(parseQty("  12  ")).toEqual({ ok: true, value: 12 });
  });

  it("menolak kosong", () => {
    expect(parseQty("").ok).toBe(false);
    expect(parseQty("   ").ok).toBe(false);
  });

  it("menolak nol, negatif, desimal, dan bukan angka", () => {
    for (const bad of ["0", "-3", "1.5", "abc", "1e3", "2,5"]) {
      expect(parseQty(bad).ok).toBe(false);
    }
  });

  it("menolak di atas batas maksimum", () => {
    expect(parseQty(String(MAX_QTY)).ok).toBe(true);
    expect(parseQty(String(MAX_QTY + 1)).ok).toBe(false);
  });
});
