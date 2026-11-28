import type { Product } from "../api/types";

export const LOW_STOCK_THRESHOLD = 10;

export function isLowStock(stock: number): boolean {
  return stock <= LOW_STOCK_THRESHOLD;
}

export type ProductStatus = "active" | "inactive" | "low";

export function productStatus(p: Pick<Product, "is_active" | "stock">): ProductStatus {
  if (!p.is_active) return "inactive";
  return isLowStock(p.stock) ? "low" : "active";
}
