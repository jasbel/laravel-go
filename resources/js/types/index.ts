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

export type ProductStatus = 'draft' | 'published';

export type Product = {
    id: number;
    category_id: number;
    name: string;
    slug: string;
    description: string | null;
    price: string;
    active: boolean;
    status: ProductStatus;
    created_at: string;
    updated_at: string;
    category?: Category;
    variants: ProductVariant[];
    images: ProductImage[];
};

/** A word the capture screen offers as a chip while naming a product. */
export type ProductPreset = {
    id: number;
    category_id: number | null;
    kind: string;
    value: string;
    position: number;
};

/** What the vision model read in a product's photo. */
export type ProductSuggestion = {
    id: number;
    product_id: number;
    image_path: string;
    name: string;
    description: string;
    color: string;
    category_id: number | null;
    created_at: string;
};

/** A photo as the capture screen's upload endpoint returns it. */
export type ProductPhoto = {
    id: number;
    path: string;
    position: number;
    url: string;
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
    user_id: number | null;
    customer_name: string;
    customer_email: string;
    customer_phone: string | null;
    customer_ci: string | null;
    customer_city: string | null;
    total: string;
    currency: string;
    paid_at: string | null;
    cancelled_at: string | null;
    created_at: string;
    user?: User;
    items?: OrderItem[];
    payments?: Payment[];
};
