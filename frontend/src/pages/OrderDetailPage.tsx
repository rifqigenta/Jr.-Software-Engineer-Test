import { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { ApiError, cancelOrder, getOrder } from "../api/client";
import type { Order } from "../api/types";
import { formatRupiah } from "../lib/format";

type Result = { key: string; ok: true; data: Order } | { key: string; ok: false; message: string };

export default function OrderDetailPage() {
  const { id } = useParams();
  const orderId = Number(id);
  const valid = Number.isInteger(orderId) && orderId > 0;

  const [reloadCount, setReloadCount] = useState(0);
  const [result, setResult] = useState<Result | null>(null);
  const [confirming, setConfirming] = useState(false);
  const [cancelling, setCancelling] = useState(false);
  const [cancelError, setCancelError] = useState<string | null>(null);

  const requestKey = `${orderId}|${reloadCount}`;

  useEffect(() => {
    if (!valid) return;
    let ignore = false;
    getOrder(orderId)
      .then((data) => {
        if (!ignore) setResult({ key: requestKey, ok: true, data });
      })
      .catch((err: unknown) => {
        if (!ignore) {
          const message = err instanceof Error ? err.message : "Terjadi kesalahan";
          setResult({ key: requestKey, ok: false, message });
        }
      });
    return () => {
      ignore = true;
    };
  }, [valid, orderId, requestKey]);

  async function handleCancel() {
    setCancelling(true);
    setCancelError(null);
    try {
      const updated = await cancelOrder(orderId);
      setResult({ key: requestKey, ok: true, data: updated });
      setConfirming(false);
    } catch (err) {
      if (err instanceof ApiError && err.code === "ORDER_ALREADY_CANCELLED") {
        setConfirming(false);
        setReloadCount((c) => c + 1);
      } else {
        setCancelError(err instanceof Error ? err.message : "Terjadi kesalahan");
      }
    } finally {
      setCancelling(false);
    }
  }

  if (!valid) {
    return (
      <section>
        <h1>Order</h1>
        <p className='state state-error'>ID order tidak valid.</p>
      </section>
    );
  }

  const current = result !== null && result.key === requestKey ? result : null;

  return (
    <section>
      <h1>Order #{orderId}</h1>

      {current === null && <p className='state'>Loading order…</p>}

      {current !== null && !current.ok && (
        <div className='state state-error' role='alert'>
          <p>Failed to load order: {current.message}</p>
          <button type='button' onClick={() => setReloadCount((c) => c + 1)}>
            Retry
          </button>
        </div>
      )}

      {current !== null && current.ok && <OrderView order={current.data} onCancelClick={() => setConfirming(true)} />}

      {confirming && (
        <div className='modal-overlay'>
          <div className='modal' role='alertdialog' aria-modal='true' aria-labelledby='cancel-title'>
            <h2 id='cancel-title'>Cancel order #{orderId}?</h2>
            <p className='modal-sub'>Stok seluruh item akan dikembalikan. Tindakan ini tidak dapat dibatalkan.</p>
            {cancelError !== null && (
              <div className='form-error' role='alert'>
                {cancelError}
              </div>
            )}
            <div className='modal-actions'>
              <button type='button' onClick={() => setConfirming(false)} disabled={cancelling}>
                Keep order
              </button>
              <button type='button' className='primary danger' onClick={handleCancel} disabled={cancelling}>
                {cancelling ? "Cancelling…" : "Yes, cancel order"}
              </button>
            </div>
          </div>
        </div>
      )}
    </section>
  );
}

function OrderView({ order, onCancelClick }: { order: Order; onCancelClick: () => void }) {
  const cancelled = order.status === "CANCELLED";
  return (
    <div className='card'>
      <dl className='detail-meta'>
        <dt>Customer</dt>
        <dd>{order.customer}</dd>
        <dt>Status</dt>
        <dd>
          <span className={`badge ${cancelled ? "badge-inactive" : "badge-active"}`}>{order.status}</span>
        </dd>
        <dt>Created</dt>
        <dd>{new Date(order.created_at).toLocaleString("id-ID")}</dd>
        {order.cancelled_at !== null && (
          <>
            <dt>Cancelled</dt>
            <dd>{new Date(order.cancelled_at).toLocaleString("id-ID")}</dd>
          </>
        )}
      </dl>

      <div className='table-wrap'>
        <table>
          <thead>
            <tr>
              <th>SKU</th>
              <th>Name</th>
              <th className='num'>Qty</th>
              <th className='num'>Unit price</th>
              <th className='num'>Subtotal</th>
            </tr>
          </thead>
          <tbody>
            {order.items.map((it) => (
              <tr key={it.sku}>
                <td className='mono'>{it.sku}</td>
                <td>{it.name}</td>
                <td className='num'>{it.qty}</td>
                <td className='num'>{formatRupiah(it.unit_price)}</td>
                <td className='num'>{formatRupiah(it.qty * it.unit_price)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <p className='order-total'>Total: {formatRupiah(order.total)}</p>

      <div className='page-actions'>
        <Link to='/'>Back to products</Link>
        {!cancelled && (
          <button type='button' className='primary danger' onClick={onCancelClick}>
            Cancel order
          </button>
        )}
      </div>
    </div>
  );
}
