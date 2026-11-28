import type { ApiErrorBody, CreateOrderInput, ErrorDetails, Health, MovementList, Order, Product, ProductInput, ProductList, ProductStatusFilter, StockInput } from "./types";

const BASE_URL = "/api";

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly details: ErrorDetails | undefined;

  constructor(status: number, code: string, message: string, details?: ErrorDetails) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.details = details;
  }
}

function isErrorBody(value: unknown): value is ApiErrorBody {
  if (typeof value !== "object" || value === null) return false;
  const err = (value as { error?: unknown }).error;
  if (typeof err !== "object" || err === null) return false;
  const { code, message } = err as { code?: unknown; message?: unknown };
  return typeof code === "string" && typeof message === "string";
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  let res: Response;
  try {
    res = await fetch(`${BASE_URL}${path}`, {
      method,
      headers: body !== undefined ? { "Content-Type": "application/json" } : undefined,
      body: body !== undefined ? JSON.stringify(body) : undefined,
    });
  } catch {
    throw new ApiError(0, "NETWORK_ERROR", "Tidak dapat terhubung ke server");
  }

  if (res.status === 204) return undefined as T;

  const payload: unknown = await res.json().catch(() => null);
  if (!res.ok) {
    if (isErrorBody(payload)) {
      const { code, message, details } = payload.error;
      throw new ApiError(res.status, code, message, details);
    }
    throw new ApiError(res.status, "UNKNOWN", `Request gagal (${res.status})`);
  }
  return payload as T;
}

export interface ListProductsParams {
  search?: string;
  status?: ProductStatusFilter;
  page?: number;
  limit?: number;
}

export function getHealth(): Promise<Health> {
  return request<Health>("GET", "/health");
}

export function listProducts(params: ListProductsParams = {}): Promise<ProductList> {
  const query = new URLSearchParams();
  if (params.search) query.set("search", params.search);
  if (params.status && params.status !== "all") query.set("status", params.status);
  if (params.page) query.set("page", String(params.page));
  if (params.limit) query.set("limit", String(params.limit));
  const qs = query.toString();
  return request<ProductList>("GET", `/products${qs ? `?${qs}` : ""}`);
}

const ALL_PAGE_SIZE = 100;

export async function listAllProducts(): Promise<{ products: Product[]; total: number }> {
  const first = await listProducts({ page: 1, limit: ALL_PAGE_SIZE });
  const products = [...first.data];
  const pages = Math.ceil(first.total / ALL_PAGE_SIZE);
  for (let page = 2; page <= pages; page++) {
    const next = await listProducts({ page, limit: ALL_PAGE_SIZE });
    products.push(...next.data);
  }
  return { products, total: first.total };
}

export function createProduct(input: ProductInput): Promise<Product> {
  return request<Product>("POST", "/products", input);
}

export function updateProduct(id: number, input: ProductInput): Promise<Product> {
  return request<Product>("PUT", `/products/${id}`, input);
}

export function deleteProduct(id: number): Promise<void> {
  return request<void>("DELETE", `/products/${id}`);
}

export function adjustStock(id: number, input: StockInput): Promise<Product> {
  return request<Product>("POST", `/products/${id}/stock`, input);
}

export function listMovements(id: number): Promise<MovementList> {
  return request<MovementList>("GET", `/products/${id}/movements`);
}

export function createOrder(input: CreateOrderInput): Promise<Order> {
  return request<Order>("POST", "/orders", input);
}

export function getOrder(id: number): Promise<Order> {
  return request<Order>("GET", `/orders/${id}`);
}

export function cancelOrder(id: number): Promise<Order> {
  return request<Order>("POST", `/orders/${id}/cancel`);
}
