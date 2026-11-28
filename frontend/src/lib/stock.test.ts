import { describe, expect, it } from "vitest";
import { isLowStock, productStatus } from "./stock";

describe("isLowStock", () => {
  it("is low at 10 or below", () => {
    expect(isLowStock(0)).toBe(true);
    expect(isLowStock(10)).toBe(true);
    expect(isLowStock(11)).toBe(false);
  });
});

describe("productStatus", () => {
  it("returns inactive regardless of stock", () => {
    expect(productStatus({ is_active: false, stock: 3 })).toBe("inactive");
  });
  it("returns low for active products with low stock", () => {
    expect(productStatus({ is_active: true, stock: 5 })).toBe("low");
  });
  it("returns active otherwise", () => {
    expect(productStatus({ is_active: true, stock: 50 })).toBe("active");
  });
});
