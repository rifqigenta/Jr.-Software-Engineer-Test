import { describe, expect, it } from "vitest";
import { buildOrderInput } from "./orderForm";

describe("buildOrderInput", () => {
  it("membangun input valid tanpa harga", () => {
    const res = buildOrderInput("  Budi ", [
      { key: 1, sku: "SKU001", qtyText: "2" },
      { key: 2, sku: "SKU002", qtyText: "1" },
    ]);
    expect(res).toEqual({
      ok: true,
      input: {
        customer: "Budi",
        items: [
          { sku: "SKU001", qty: 2 },
          { sku: "SKU002", qty: 1 },
        ],
      },
    });
  });

  it("menolak customer kosong", () => {
    const res = buildOrderInput("   ", [{ key: 1, sku: "A", qtyText: "1" }]);
    expect(res.ok).toBe(false);
    if (!res.ok) expect(res.errors.customer).toBeDefined();
  });

  it("menolak items kosong", () => {
    const res = buildOrderInput("Budi", []);
    expect(res.ok).toBe(false);
    if (!res.ok) expect(res.errors.items).toBeDefined();
  });

  it("menolak SKU belum dipilih dan qty tidak valid", () => {
    const res = buildOrderInput("Budi", [
      { key: 1, sku: "", qtyText: "1" },
      { key: 2, sku: "B", qtyText: "0" },
    ]);
    expect(res.ok).toBe(false);
    if (!res.ok) {
      expect(res.errors.rows[1]).toBeDefined();
      expect(res.errors.rows[2]).toBeDefined();
    }
  });

  it("menolak SKU duplikat", () => {
    const res = buildOrderInput("Budi", [
      { key: 1, sku: "A", qtyText: "1" },
      { key: 2, sku: "A", qtyText: "1" },
    ]);
    expect(res.ok).toBe(false);
    if (!res.ok) expect(res.errors.rows[2]).toBeDefined();
  });
});
