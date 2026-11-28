import { useEffect, useRef, useState } from "react";
import type { FormEvent } from "react";
import { Link } from "react-router-dom";
import { ApiError, createOrder, listProducts } from "../api/client";
import type { Order, Product } from "../api/types";
import { formatRupiah } from "../lib/format";
import { buildOrderInput } from "../lib/orderForm";
import type { OrderFormErrors, OrderRow } from "../lib/orderForm";

type ProductsResult = { key: number; ok: true; products: Product[] } | { key: number; ok: false; message: string };

const NO_ERRORS: OrderFormErrors = { rows: {} };

function describeError(err: unknown): string {
  if (err instanceof ApiError && err.code === "INSUFFICIENT_STOCK") {
    const sku = err.details?.sku ?? "produk";
    const parts = [`Stok tidak cukup untuk ${sku}.`];
    if (err.details?.available !== undefined) parts.push(`Tersedia: ${err.details.available}.`);
    if (err.details?.requested !== undefined) parts.push(`Diminta: ${err.details.requested}.`);
    parts.push("Order tidak dibuat dan stok tidak berubah.");
    return parts.join(" ");
  }
  return err instanceof Error ? err.message : "Terjadi kesalahan";
}

export default function CreateOrderPage() {
  const [reloadCount, setReloadCount] = useState(0);
  const [productsResult, setProductsResult] = useState<ProductsResult | null>(null);

  const [customer, setCustomer] = useState("");
  const [rows, setRows] = useState<OrderRow[]>([{ key: 1, sku: "", qtyText: "" }]);
  const nextKey = useRef(2);

  const [errors, setErrors] = useState<OrderFormErrors>(NO_ERRORS);
  const [formError, setFormError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [created, setCreated] = useState<Order | null>(null);

  useEffect(() => {
    let ignore = false;
    listProducts({ status: "active", limit: 100 })
      .then((data) => {
        if (!ignore) setProductsResult({ key: reloadCount, ok: true, products: data.data });
      })
      .catch((err: unknown) => {
        if (!ignore) {
          const message = err instanceof Error ? err.message : "Terjadi kesalahan";
          setProductsResult({ key: reloadCount, ok: false, message });
        }
      });
    return () => {
      ignore = true;
    };
  }, [reloadCount]);

  const current = productsResult !== null && productsResult.key === reloadCount ? productsResult : null;
  const products = current !== null && current.ok ? current.products : [];

  function updateRow(key: number, patch: Partial<Omit<OrderRow, "key">>) {
    setRows((rs) => rs.map((r) => (r.key === key ? { ...r, ...patch } : r)));
  }

  function addRow() {
    const key = nextKey.current++;
    setRows((rs) => [...rs, { key, sku: "", qtyText: "" }]);
  }

  function removeRow(key: number) {
    setRows((rs) => rs.filter((r) => r.key !== key));
  }

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (submitting) return;

    const built = buildOrderInput(customer, rows);
    if (!built.ok) {
      setErrors(built.errors);
      setFormError(null);
      return;
    }

    setErrors(NO_ERRORS);
    setFormError(null);
    setSubmitting(true);
    try {
      const order = await createOrder(built.input);
      setCreated(order);
    } catch (err) {
      setFormError(describeError(err));
    } finally {
      setSubmitting(false);
    }
  }

  function resetForm() {
    setCreated(null);
    setCustomer("");
    setRows([{ key: nextKey.current++, sku: "", qtyText: "" }]);
    setErrors(NO_ERRORS);
    setFormError(null);
    setReloadCount((c) => c + 1);
  }

  if (created !== null) {
    return (
      <section>
        <h1>Order created</h1>
        <div className='card'>
          <p>
            Order <strong>#{created.id}</strong> untuk <strong>{created.customer}</strong> berhasil dibuat.
          </p>
          <ul className='summary-list'>
            {created.items.map((it) => (
              <li key={it.sku}>
                <span className='mono'>{it.sku}</span> {it.name} · {it.qty} × {formatRupiah(it.unit_price)}
              </li>
            ))}
          </ul>
          <p className='order-total'>Total: {formatRupiah(created.total)}</p>
          <div className='page-actions'>
            <Link to={`/orders/${created.id}`}>View order</Link>
            <button type='button' onClick={resetForm}>
              Create another
            </button>
          </div>
        </div>
      </section>
    );
  }

  return (
    <section>
      <h1>Create Order</h1>

      {current === null && <p className='state'>Loading products…</p>}

      {current !== null && !current.ok && (
        <div className='state state-error' role='alert'>
          <p>Failed to load products: {current.message}</p>
          <button type='button' onClick={() => setReloadCount((c) => c + 1)}>
            Retry
          </button>
        </div>
      )}

      {current !== null && current.ok && (
        <form className='card order-form' onSubmit={handleSubmit} noValidate>
          <div className='field'>
            <label htmlFor='order-customer'>Customer</label>
            <input id='order-customer' type='text' value={customer} onChange={(e) => setCustomer(e.target.value)} disabled={submitting} aria-invalid={errors.customer !== undefined} />
            {errors.customer !== undefined && <p className='field-error'>{errors.customer}</p>}
          </div>

          <div className='field'>
            <label>Items</label>
            {rows.map((row) => (
              <div key={row.key} className='item-row-wrap'>
                <div className='item-row'>
                  <select aria-label='Produk' value={row.sku} onChange={(e) => updateRow(row.key, { sku: e.target.value })} disabled={submitting}>
                    <option value=''>Pilih produk…</option>
                    {products.map((p) => (
                      <option key={p.sku} value={p.sku}>
                        {p.sku} — {p.name} (stok {p.stock})
                      </option>
                    ))}
                  </select>
                  <input
                    type='text'
                    inputMode='numeric'
                    aria-label='Quantity'
                    placeholder='Qty'
                    value={row.qtyText}
                    onChange={(e) => updateRow(row.key, { qtyText: e.target.value })}
                    disabled={submitting}
                  />
                  <button type='button' onClick={() => removeRow(row.key)} disabled={submitting || rows.length === 1}>
                    Remove
                  </button>
                </div>
                {errors.rows[row.key] !== undefined && <p className='field-error'>{errors.rows[row.key]}</p>}
              </div>
            ))}
            {errors.items !== undefined && <p className='field-error'>{errors.items}</p>}
            <button type='button' onClick={addRow} disabled={submitting}>
              + Add item
            </button>
          </div>

          {formError !== null && (
            <div className='form-error' role='alert'>
              {formError}
            </div>
          )}

          <button type='submit' className='primary' disabled={submitting}>
            {submitting ? "Submitting…" : "Create order"}
          </button>
        </form>
      )}
    </section>
  );
}
