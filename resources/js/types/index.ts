export type AdminScope = 'all' | 'apparel' | 'toys' | 'bazar' | 'perfumes';

export type StoreSection = 'apparel' | 'toys' | 'bazar' | 'perfumes';

export type MainStoreSection = 'apparel' | 'toys' | 'bazar';

export type ProductCondition = 'new' | 'open_box' | 'used';

export type User = {
    id: number;
    name: string;
    email: string;
    is_admin: boolean;
    admin_scope?: AdminScope | null;
};

export type Category = {
    id: number;
    section?: StoreSection;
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
    section?: StoreSection;
    category_id: number;
    name: string;
    slug: string;
    brand?: string | null;
    gender?: string | null;
    fragrance_type?: string | null;
    volume?: string | null;
    condition?: ProductCondition | null;
    description: string | null;
    catalog_price?: string | null;
    price: string;
    cost_price?: string | null;
    min_price?: string | null;
    auto_approve_offers?: boolean;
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
    original_unit_price?: string | null;
    unit_price: string;
    cost_unit_price?: string | null;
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

/** Por dónde entró el abono: el QR del banco, un comprobante del cliente, o
    plata que la tienda cobró en mano. */
export type PaymentKind = 'qr' | 'voucher' | 'manual';

export type Payment = {
    id: number;
    order_id: number;
    /** El abono de este pago, que puede ser una parte del pedido. */
    amount: string;
    status: PaymentStatus;
    kind: PaymentKind;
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

/** Un pedido de la tienda, o una deuda cargada a mano de antes del sistema. */
export type OrderKind = 'store' | 'carryover';

export type PaymentMode = 'prepaid' | 'on_delivery';

export type AgreementSource = 'customer_request' | 'seller_offer' | 'order_adjustment';

export type AgreementStatus = 'pending' | 'approved' | 'countered' | 'rejected' | 'redeemed' | 'expired' | 'cancelled';

export type PriceAgreementItem = {
    id: number;
    price_agreement_id: number;
    product_id: number;
    variant_id: number | null;
    product_name: string;
    presentation: string;
    quantity: number;
    regular_unit_price: string;
    agreed_unit_price: string;
    cost_unit_price: string | null;
    product?: Product;
};

export type PriceAgreement = {
    id: number;
    code: string;
    token: string | null;
    section: StoreSection;
    source: AgreementSource;
    status: AgreementStatus;
    auto_approved: boolean;
    user_id: number | null;
    customer_name: string | null;
    customer_phone: string | null;
    original_total: string;
    proposed_total: string | null;
    agreed_total: string | null;
    cost_total: string | null;
    customer_note: string | null;
    seller_note: string | null;
    reviewed_by_id: number | null;
    reviewed_at: string | null;
    expires_at: string | null;
    redeemed_order_id: number | null;
    redeemed_at: string | null;
    created_at: string;
    reviewed_by?: User;
    redeemed_order?: Order;
    items?: PriceAgreementItem[];
};

export type PerfumeSettings = {
    seller_name: string;
    whatsapp: string;
    allowed_cities: string[];
    allow_on_delivery: boolean;
    agreement_hours: number;
};

export type Order = {
    id: number;
    section?: StoreSection;
    status: OrderStatus;
    kind: OrderKind;
    payment_mode?: PaymentMode;
    user_id: number | null;
    price_agreement_id?: number | null;
    customer_name: string;
    customer_email: string;
    customer_phone: string | null;
    customer_ci: string | null;
    customer_city: string | null;
    delivery_option_id: number | null;
    delivery_option_name: string | null;
    delivery_option_detail: string | null;
    delivery_note: string | null;
    original_total?: string | null;
    discount_amount?: string;
    agreement_note?: string | null;
    total: string;
    /** La suma de los abonos confirmados: el saldo es el total menos esto. */
    paid_amount: string;
    currency: string;
    paid_at: string | null;
    cancelled_at: string | null;
    delivered_at: string | null;
    created_at: string;
    user?: User;
    price_agreement?: PriceAgreement;
    items?: OrderItem[];
    payments?: Payment[];
};

/** Una opción fija de entrega que la tienda ofrece por ciudad o para todo el país. */
export type DeliveryOption = {
    id: number;
    section?: StoreSection | null;
    city: string | null;
    name: string;
    description: string | null;
    position: number;
    is_personal?: boolean;
    active: boolean;
};

/** Lo que un cliente le debe a la tienda, sumando todos sus pedidos con saldo. */
export type Debt = {
    phone: string;
    name: string;
    city: string | null;
    user_id: number | null;
    orders: number;
    total: string;
    paid: string;
    balance: string;
    last_order_at: string;
    last_payment_at: string | null;
};

/** Los ajustes de cobranza de la tienda. */
export type StoreSettings = {
    /** Qué porcentaje del total pide el primer abono para reservar. Cero no pide anticipo. */
    min_deposit_percent: number;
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
