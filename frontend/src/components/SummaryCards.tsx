import { useEffect, useState } from "react";
import { listAllProducts } from "../api/client";
import type { InventorySummary } from "../api/types";
import { formatRupiah } from "../lib/format";
import { computeSummary } from "../lib/summary";

type Result = { key: string; ok: true; data: InventorySummary } | { key: string; ok: false; message: string };

export default function SummaryCards({ refreshKey }: { refreshKey: number }) {
  const [retryCount, setRetryCount] = useState(0);
  const [result, setResult] = useState<Result | null>(null);
  const requestKey = `${refreshKey}|${retryCount}`;

  useEffect(() => {
    let ignore = false;
    listAllProducts()
      .then(({ products, total }) => {
        if (!ignore) setResult({ key: requestKey, ok: true, data: computeSummary(products, total) });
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
  }, [requestKey]);

  const isCurrent = result !== null && result.key === requestKey;
  const data = result !== null && result.ok ? result.data : null;
  const error = isCurrent && result !== null && !result.ok ? result.message : null;

  if (error !== null) {
    return (
      <div className='state state-error summary-state' role='alert'>
        <p>Failed to load summary: {error}</p>
        <button type='button' onClick={() => setRetryCount((c) => c + 1)}>
          Retry
        </button>
      </div>
    );
  }

  if (data === null) {
    return <p className='state summary-state'>Loading summary…</p>;
  }

  return (
    <div className={`summary-cards${isCurrent ? "" : " stale"}`} aria-busy={!isCurrent}>
      <Card label='Total products' value={String(data.total_products)} />
      <Card label='Active products' value={String(data.active_products)} />
      <Card label='Total stock value' value={formatRupiah(data.total_stock_value)} />
      <Card label='Low-stock count' value={String(data.low_stock_count)} />
    </div>
  );
}

function Card({ label, value }: { label: string; value: string }) {
  return (
    <div className='summary-card'>
      <div className='label'>{label}</div>
      <div className='value'>{value}</div>
    </div>
  );
}
