import type { ProductStatus } from "../lib/stock";

const LABELS: Record<ProductStatus, string> = {
  active: "Active",
  inactive: "Inactive",
  low: "Low stock",
};

export default function StatusBadge({ status }: { status: ProductStatus }) {
  return <span className={`badge badge-${status}`}>{LABELS[status]}</span>;
}
