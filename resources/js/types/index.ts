export type User = {
    id: number;
    name: string;
    email: string;
    is_admin: boolean;
};

export type Category = {
    id: number;
    name: string;
    slug: string;
    products_count?: number;
};

export type ProductImage = {
    id: number;
    product_id: number;
    path: string;
    position: number;
};

export type ProductVariant = {
    id: number;
    product_id: number;
    size: string;
    stock: number;
};

export type Product = {
    id: number;
    category_id: number;
    name: string;
    slug: string;
    description: string | null;
    price: string;
    active: boolean;
    created_at: string;
    updated_at: string;
    category?: Category;
    variants: ProductVariant[];
    images: ProductImage[];
};

export type OrderStatus = 'pending' | 'paid' | 'cancelled';

export type OrderItem = {
    id: number;
    product_id: number | null;
    product_name: string;
    size: string;
    unit_price: string;
    quantity: number;
    subtotal: string;
    product?: Product;
};

export type PaymentStatus = 'pending' | 'review' | 'paid' | 'rejected' | 'expired';

export type Payment = {
    id: number;
    order_id: number;
    amount: string;
    status: PaymentStatus;
    qr_payload: string | null;
    expires_at: string | null;
    voucher_note: string | null;
    review_reason: string | null;
    rejection_reason: string | null;
    reviewed_by_id: number | null;
    reviewed_at: string | null;
    paid_at: string | null;
    created_at: string;
    reviewed_by?: User;
    order?: Order;
};

export type Order = {
    id: number;
    status: OrderStatus;
    customer_name: string;
    customer_email: string;
    customer_phone: string | null;
    total: string;
    currency: string;
    paid_at: string | null;
    cancelled_at: string | null;
    created_at: string;
    items?: OrderItem[];
    payments?: Payment[];
};
