import { useEffect, useState } from "react";
import { listProducts } from "../api/client";
import type { Product, ProductList, ProductStatusFilter } from "../api/types";
import StatusBadge from "../components/StatusBadge";
import SummaryCards from "../components/SummaryCards";
import { useDebouncedValue } from "../hooks/useDebouncedValue";
import { formatRupiah, timeAgo } from "../lib/format";
import { productStatus } from "../lib/stock";
import AdjustStockModal from "../components/AdjustStockModal";

const PAGE_SIZE = 10;
const SEARCH_DEBOUNCE_MS = 400;

const FILTERS: { value: ProductStatusFilter; label: string }[] = [
  { value: "all", label: "All" },
  { value: "active", label: "Active" },
  { value: "inactive", label: "Inactive" },
  { value: "low", label: "Low stock" },
];

type Result = { key: string; ok: true; data: ProductList } | { key: string; ok: false; message: string };

export default function ProductsPage() {
  const [searchText, setSearchText] = useState("");
  const debouncedSearch = useDebouncedValue(searchText.trim(), SEARCH_DEBOUNCE_MS);
  const [status, setStatus] = useState<ProductStatusFilter>("all");
  const [reloadCount, setReloadCount] = useState(0);
  const [result, setResult] = useState<Result | null>(null);
  const [adjusting, setAdjusting] = useState<Product | null>(null);

  const scope = `${status}|${debouncedSearch}`;
  const [pageState, setPageState] = useState({ page: 1, scope });
  const page = pageState.scope === scope ? pageState.page : 1;
  const goToPage = (p: number) => setPageState({ page: p, scope });

  const requestKey = `${scope}|${page}|${reloadCount}`;

  useEffect(() => {
    let cancelled = false;
    listProducts({ search: debouncedSearch, status, page, limit: PAGE_SIZE })
      .then((data) => {
        if (!cancelled) setResult({ key: requestKey, ok: true, data });
      })
      .catch((err: unknown) => {
        if (!cancelled) {
          const message = err instanceof Error ? err.message : "Terjadi kesalahan";
          setResult({ key: requestKey, ok: false, message });
        }
      });
    return () => {
      cancelled = true;
    };
  }, [requestKey, debouncedSearch, status, page]);

  const current = result !== null && result.key === requestKey ? result : null;
  const data = current !== null && current.ok ? current.data : null;
  const failure = current !== null && !current.ok ? current.message : null;
  const products = data?.data ?? [];
  const totalPages = data ? Math.max(1, Math.ceil(data.total / data.limit)) : 1;
  const filtersActive = status !== "all" || debouncedSearch !== "";

  return (
    <section>
      <h1>Products</h1>
      <SummaryCards refreshKey={reloadCount} />

      <div className='toolbar'>
        <input type='search' placeholder='Search SKU or name…' aria-label='Search products' value={searchText} onChange={(e) => setSearchText(e.target.value)} />
        <div className='filters' role='group' aria-label='Filter products'>
          {FILTERS.map((f) => (
            <button key={f.value} type='button' aria-pressed={status === f.value} onClick={() => setStatus(f.value)}>
              {f.label}
            </button>
          ))}
        </div>
      </div>

      {current === null && <p className='state'>Loading products…</p>}

      {failure !== null && (
        <div className='state state-error' role='alert'>
          <p>Failed to load products: {failure}</p>
          <button type='button' onClick={() => setReloadCount((c) => c + 1)}>
            Retry
          </button>
        </div>
      )}

      {data !== null && products.length === 0 && <p className='state'>No products found.{filtersActive ? " Try a different search or filter." : ""}</p>}

      {products.length > 0 && (
        <div className='table-wrap'>
          <table>
            <thead>
              <tr>
                <th>SKU</th>
                <th>Name</th>
                <th className='num'>Price</th>
                <th className='num'>Stock</th>
                <th>Status</th>
                <th>Last movement</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {products.map((p) => (
                <tr key={p.id}>
                  <td className='mono'>{p.sku}</td>
                  <td>{p.name}</td>
                  <td className='num'>{formatRupiah(p.price)}</td>
                  <td className='num'>{p.stock}</td>
                  <td>
                    <StatusBadge status={productStatus(p)} />
                  </td>
                  <td title={p.last_movement_at ?? undefined}>{timeAgo(p.last_movement_at)}</td>
                  <td>
                    <button type='button' onClick={() => setAdjusting(p)}>
                      Adjust
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {data !== null && data.total > 0 && (
        <div className='pagination'>
          <span>
            Page {page} of {totalPages} · {data.total} products
          </span>
          <button type='button' onClick={() => goToPage(page - 1)} disabled={page <= 1}>
            Previous
          </button>
          <button type='button' onClick={() => goToPage(page + 1)} disabled={page >= totalPages}>
            Next
          </button>
        </div>
      )}
      {adjusting !== null && (
        <AdjustStockModal
          product={adjusting}
          onClose={() => setAdjusting(null)}
          onSaved={() => {
            setAdjusting(null);
            setReloadCount((c) => c + 1);
          }}
        />
      )}
    </section>
  );
}
