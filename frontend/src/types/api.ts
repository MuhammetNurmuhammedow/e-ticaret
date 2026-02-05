// TypeScript type definitions matching backend API responses

export interface APIResponse<T> {
    success: boolean;
    data?: T;
    meta?: PaginationMeta;
    error?: APIError;
}

export interface PaginationMeta {
    page: number;
    limit: number;
    total: number;
    total_pages: number;
}

export interface APIError {
    code: string;
    message: string;
    details?: Record<string, any>;
}

// User types
export interface User {
    id: string;
    email: string;
    roles: string[];
    addresses: Address[];
    created_at: string;
    updated_at: string;
}

export interface Address {
    id: string;
    label: "home" | "work" | "other";
    full_name: string;
    phone: string;
    street: string;
    city: string;
    state: string;
    postal_code: string;
    country: string;
    is_default: boolean;
}

export interface LoginRequest {
    email: string;
    password: string;
}

export interface RegisterRequest {
    email: string;
    password: string;
}

export interface LoginResponse {
    token: string;
    user: User;
}

// Product types
export interface Product {
    id: string;
    sku: string;
    name: string;
    description: string;
    price: number; // Converted from Decimal128 on backend
    category: string;
    brand: string;
    images: string[];
    attributes?: Record<string, any>;
    stock_quantity: number;
    is_active: boolean;
    created_at: string;
    updated_at: string;
}

export interface CreateProductRequest {
    sku: string;
    name: string;
    description: string;
    price: number;
    category: string;
    brand: string;
    images?: string[];
    attributes?: Record<string, any>;
    stock_quantity: number;
}

// Order types
export type OrderStatus = "pending" | "paid" | "shipped" | "delivered" | "cancelled";

export interface Order {
    id: string;
    user_id: string;
    order_number: string;
    items: OrderItem[];
    total_amount: number;
    status: OrderStatus;
    shipping_address: Address;
    payment_method: string;
    payment_id?: string;
    notes?: string;
    created_at: string;
    updated_at: string;
}

export interface OrderItem {
    product_id: string;
    sku: string;
    name: string;
    price: number;
    quantity: number;
    subtotal: number;
    image_url?: string;
}

export interface CreateOrderRequest {
    items: Array<{
        product_id: string;
        quantity: number;
    }>;
    shipping_address_id: string;
    payment_method: string;
    notes?: string;
}

// Cart types (client-side only)
export interface CartItem {
    product: Product;
    quantity: number;
}
