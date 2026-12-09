/** The JSON the Laravel Go API sends to the store. Money always arrives as a decimal string. */

export type Category = {
    id: number;
    name: string;
    slug: string;
    products_count?: number;
};

export type ProductCard = {
    id: number;
    slug: string;
    name: string;
    price: string;
    image: string | null;
    category: Category;
    in_stock: boolean;
    sizes: string[];
};

export type Product = ProductCard & {
    description: string | null;
    images: { id: number; url: string }[];
    variants: { id: number; size: string; stock: number }[];
};

export type Catalog = {
    categories: Category[];
    category: Category | null;
    query: string;
    products: ProductCard[];
    /** Where this page of the catalog stands, so more pages can be offered. */
    page: { current: number; last: number; total: number };
};

export type OrderStatus = 'pending' | 'paid' | 'cancelled';

export type PaymentStatus = 'pending' | 'review' | 'paid' | 'rejected' | 'expired';

export type Payment = {
    id: number;
    status: PaymentStatus;
    amount: string;
    qr_payload: string | null;
    expires_at: string | null;
    voucher_url: string | null;
    note: string | null;
    review_reason: string | null;
    rejection_reason: string | null;
};

export type Order = {
    id: number;
    code: string;
    status: OrderStatus;
    total: string;
    currency: string;
    customer: { name: string; email: string };
    items: {
        product_name: string;
        /** Category of the product, which decides how it is drawn without a photo. */
        kind: string;
        size: string;
        unit_price: string;
        quantity: number;
        subtotal: string;
        image: string | null;
    }[];
    payment: Payment | null;
    can_request_qr: boolean;
    can_upload_voucher: boolean;
    placed_at: string;
};

export type PlacedOrder = { order: Order; token: string };

export type CheckoutInput = {
    customer: { name: string; email: string; phone?: string };
    items: { variant_id: number; quantity: number }[];
};

export type Account = {
    name: string;
    last_name: string | null;
    email: string;
    /** Whether the customer confirmed their address, which is what lets the account claim guest orders. */
    verified: boolean;
    phone: string | null;
    city: string | null;
    ci: string | null;
};

/** What a browser keeps after it registers or signs in. */
export type Session = { account: Account; token: string };

/** An order as «Mis pedidos» lists it, without the products of its own page. */
export type OrderCard = {
    id: number;
    code: string;
    status: OrderStatus;
    total: string;
    currency: string;
    units: number;
    payment: Payment | null;
    placed_at: string;
};

export type RegisterInput = {
    name: string;
    last_name: string;
    email: string;
    phone: string;
    city: string;
    ci: string | null;
    password: string;
    password_confirmation: string;
};

export type ProfileInput = {
    name: string;
    last_name: string;
    phone: string;
    city: string;
    ci: string | null;
};
