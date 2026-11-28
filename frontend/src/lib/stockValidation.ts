export const MAX_QTY = 1_000_000;

export type QtyParseResult = { ok: true; value: number } | { ok: false; error: string };

export function parseQty(raw: string): QtyParseResult {
  const text = raw.trim();
  if (text === "") return { ok: false, error: "Quantity wajib diisi" };
  if (!/^\d+$/.test(text)) return { ok: false, error: "Quantity harus bilangan bulat lebih dari 0" };

  const value = Number(text);
  if (value < 1) return { ok: false, error: "Quantity harus bilangan bulat lebih dari 0" };
  if (value > MAX_QTY) return { ok: false, error: `Quantity maksimal ${MAX_QTY}` };
  return { ok: true, value };
}
