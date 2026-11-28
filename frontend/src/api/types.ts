export interface Product {
  id: number;
  sku: string;
  name: string;
  price: number;
  stock: number;
  is_active: boolean;
  created_at: string;
  last_movement_at: string | null;
}

export interface ProductList {
  data: Product[];
  page: number;
  limit: number;
  total: number;
}

export type ProductStatusFilter = "all" | "active" | "inactive" | "low";

export interface ProductInput {
  sku: string;
  name: string;
  price: number;
  is_active?: boolean;
}

export type MovementType = "in" | "out";

export interface StockMovement {
  id: number;
  product_id: number;
  type: MovementType;
  qty: number;
  note: string | null;
  created_at: string;
}

export interface MovementList {
  data: StockMovement[];
}

export interface StockInput {
  type: MovementType;
  qty: number;
  note?: string;
}

export type OrderStatus = "CREATED" | "CANCELLED";

export interface OrderItem {
  sku: string;
  name: string;
  qty: number;
  unit_price: number;
}

export interface Order {
  id: number;
  customer: string;
  status: OrderStatus;
  total: number;
  created_at: string;
  cancelled_at: string | null;
  items: OrderItem[];
}

export interface OrderItemInput {
  sku: string;
  qty: number;
}

export interface CreateOrderInput {
  customer: string;
  items: OrderItemInput[];
}

export interface ErrorDetails {
  sku?: string;
  available?: number;
  requested?: number;
}

export interface ApiErrorBody {
  error: {
    code: string;
    message: string;
    details?: ErrorDetails;
  };
}

export interface Health {
  status: string;
}

export interface InventorySummary {
  total_products: number;
  active_products: number;
  total_stock_value: number;
  low_stock_count: number;
}
