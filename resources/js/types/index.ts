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
    /** Lo que cuesta la docena surtida. «0» significa que el producto no se vende por mayor. */
    dozen_price: string;
    active: boolean;
    /** Si está encendido, la vitrina permite encargarlo por WhatsApp cuando no hay stock. */
    on_order: boolean;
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
    /** De qué paquete salió la línea: 12 en una docena surtida, vacío en una venta por unidad. */
    pack_units: number | null;
    product?: Product;
};

/** Un QR fijo o una cuenta bancaria: las formas de pago que la tienda verifica a mano. */
export type PaymentMethodKind = 'qr' | 'bank';

export type PaymentMethod = {
    id: number;
    kind: PaymentMethodKind;
    bank: string;
    holder: string;
    document: string | null;
    account: string | null;
    account_kind: string | null;
    image_path: string | null;
    note: string | null;
    active: boolean;
    /** La URL pública del QR, armada por el servidor. */
    image_url: string | null;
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
    /** A qué QR o cuenta dice el cliente que pagó, cuando mandó un comprobante. */
    payment_method_id: number | null;
    reviewed_by?: User;
    order?: Order;
    payment_method?: PaymentMethod;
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
    delivery_option_id: number | null;
    delivery_option_name: string | null;
    delivery_option_detail: string | null;
    delivery_note: string | null;
    total: string;
    currency: string;
    paid_at: string | null;
    cancelled_at: string | null;
    delivered_at: string | null;
    created_at: string;
    user?: User;
    items?: OrderItem[];
    payments?: Payment[];
};

/** Una opción fija de entrega que la tienda ofrece por ciudad o para todo el país. */
export type DeliveryOption = {
    id: number;
    city: string | null;
    name: string;
    description: string | null;
    position: number;
    active: boolean;
};

/** Las tallas que la tienda maneja, en los grupos en los que las vende. */
export type SizeGroup = {
    name: string;
    hint: string;
    sizes: string[];
};

/** Un precio sugerido: lo que la captura propone según la categoría, una palabra del nombre y el rango de tallas. */
export type PriceRule = {
    id: number;
    category_id: number | null;
    keyword: string | null;
    from_size: string | null;
    to_size: string | null;
    unit_price: string;
    dozen_price: string;
    category?: Category;
};

/** El precio de docena acordado con un cliente para un producto. */
export type CustomerPrice = {
    id: number;
    user_id: number;
    product_id: number;
    dozen_price: string;
    user?: User;
    product?: Product;
};
