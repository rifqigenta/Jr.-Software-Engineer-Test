import type { InventorySummary, Product } from "../api/types";
import { isLowStock } from "./stock";

export function computeSummary(products: Product[], total: number): InventorySummary {
  let active = 0;
  let low = 0;
  let value = 0;
  for (const p of products) {
    if (p.is_active) active++;
    if (isLowStock(p.stock)) low++;
    value += p.price * p.stock;
  }
  return {
    total_products: total,
    active_products: active,
    total_stock_value: value,
    low_stock_count: low,
  };
}
