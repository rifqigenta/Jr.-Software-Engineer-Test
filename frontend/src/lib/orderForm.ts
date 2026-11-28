import type { CreateOrderInput, OrderItemInput } from "../api/types";
import { parseQty } from "./stockValidation";

export interface OrderRow {
  key: number;
  sku: string;
  qtyText: string;
}

export interface OrderFormErrors {
  customer?: string;
  items?: string;
  rows: Record<number, string>;
}

export type BuildOrderResult = { ok: true; input: CreateOrderInput } | { ok: false; errors: OrderFormErrors };

export function buildOrderInput(customer: string, rows: OrderRow[]): BuildOrderResult {
  const errors: OrderFormErrors = { rows: {} };

  const name = customer.trim();
  if (name === "") errors.customer = "Nama customer wajib diisi";
  if (rows.length === 0) errors.items = "Minimal satu item";

  const seen = new Set<string>();
  const items: OrderItemInput[] = [];
  for (const row of rows) {
    if (row.sku === "") {
      errors.rows[row.key] = "Pilih produk";
      continue;
    }
    if (seen.has(row.sku)) {
      errors.rows[row.key] = "Produk sudah dipilih di baris lain";
      continue;
    }
    seen.add(row.sku);
    const qty = parseQty(row.qtyText);
    if (!qty.ok) {
      errors.rows[row.key] = qty.error;
      continue;
    }
    items.push({ sku: row.sku, qty: qty.value });
  }

  const hasError = errors.customer !== undefined || errors.items !== undefined || Object.keys(errors.rows).length > 0;
  if (hasError) return { ok: false, errors };
  return { ok: true, input: { customer: name, items } };
}
