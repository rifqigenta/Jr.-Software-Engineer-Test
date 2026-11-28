import { describe, expect, it } from "vitest";
import type { Product } from "../api/types";
import { computeSummary } from "./summary";

function product(over: Partial<Product>): Product {
  return {
    id: 1,
    sku: "SKU",
    name: "Item",
    price: 1000,
    stock: 0,
    is_active: true,
    created_at: "2026-01-01T00:00:00Z",
    last_movement_at: null,
    ...over,
  };
}

describe("computeSummary", () => {
  it("menghitung total, active, low stock, dan nilai stok", () => {
    const list = [product({ id: 1, price: 10000, stock: 5 }), product({ id: 2, price: 2000, stock: 50 }), product({ id: 3, price: 500, stock: 10, is_active: false })];
    expect(computeSummary(list, 3)).toEqual({
      total_products: 3,
      active_products: 2,
      total_stock_value: 10000 * 5 + 2000 * 50 + 500 * 10,
      low_stock_count: 2,
    });
  });

  it("menangani daftar kosong", () => {
    expect(computeSummary([], 0)).toEqual({
      total_products: 0,
      active_products: 0,
      total_stock_value: 0,
      low_stock_count: 0,
    });
  });
});
