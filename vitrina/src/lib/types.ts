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
    /** Si está activo, el producto se puede encargar por WhatsApp cuando no hay stock. */
    on_order: boolean;
    sizes: string[];
};

/** Una forma de comprar al por mayor, con el precio que paga quien está mirando. */
export type Pack = {
    units: number;
    label: string;
    price: string;
};

export type Product = ProductCard & {
    description: string | null;
    images: { id: number; url: string }[];
    variants: { id: number; size: string; stock: number }[];
    /** Llega vacío para quien no tiene cuenta: el mayoreo es solo para clientes registrados. */
    packs: Pack[];
};

export type Catalog = {
    categories: Category[];
    category: Category | null;
    query: string;
    available?: string;
    sort?: string;
    products: ProductCard[];
    /** Where this page of the catalog stands, so more pages can be offered. */
    page: { current: number; last: number; total: number };
};

/**
 * A dónde puede pagar el cliente por su cuenta: escaneando el QR de la tienda,
 * o transfiriendo a una de sus cuentas. Después manda su comprobante.
 */
export type PaymentInstruction = {
    id: number;
    kind: 'qr' | 'bank';
    label: string;
    bank: string;
    holder: string;
    document: string | null;
    account: string | null;
    account_kind: string | null;
    image_url: string | null;
    note: string | null;
};

export type OrderStatus = 'pending' | 'paid' | 'cancelled';

export type PaymentStatus = 'pending' | 'review' | 'paid' | 'rejected' | 'expired';

/** Por dónde entró el abono: el QR del banco, un comprobante, o plata que la
    tienda cobró en mano. */
export type PaymentKind = 'qr' | 'voucher' | 'manual';

export type Payment = {
    id: number;
    status: PaymentStatus;
    kind: PaymentKind;
    /** Lo que cobra este abono, que puede ser una parte del pedido. */
    amount: string;
    qr_payload: string | null;
    expires_at: string | null;
    paid_at: string | null;
    voucher_url: string | null;
    note: string | null;
    review_reason: string | null;
    rejection_reason: string | null;
};

export type DeliveryOption = {
    id: number;
    city: string | null;
    name: string;
    description: string | null;
};

/** Un pedido de la tienda, o una deuda de antes que la tienda cargó a mano. */
export type OrderKind = 'store' | 'carryover';

export type Order = {
    id: number;
    code: string;
    status: OrderStatus;
    kind: OrderKind;
    total: string;
    /** Lo que el cliente ya abonó, y lo que todavía debe: se paga por partes. */
    paid: string;
    balance: string;
    /** El abono más chico que la tienda acepta ahora. Cero no pide mínimo. */
    min_payment: string;
    currency: string;
    customer: { name: string; phone: string; city: string; email: string };
    items: {
        product_name: string;
        /** Category of the product, which decides how it is drawn without a photo. */
        kind: string;
        size: string;
        unit_price: string;
        quantity: number;
        subtotal: string;
        image: string | null;
        /** De qué paquete salió la línea: 12 en una docena surtida, vacío en una venta por unidad. */
        pack_units: number | null;
    }[];
    payment: Payment | null;
    /** Todos los abonos del pedido, del último al primero. */
    payments: Payment[];
    can_request_qr: boolean;
    can_upload_voucher: boolean;
    placed_at: string;
    /** Modalidad o punto fijo de entrega elegido al comprar. */
    delivery_option_name: string | null;
    delivery_option_detail: string | null;
    /** Aclaración u horario opcional que el cliente dejó para coordinar la entrega. */
    delivery_note: string | null;
    /** Cuándo la tienda entregó el pedido en mano, o null si todavía viene. */
    delivered_at: string | null;
};

export type PlacedOrder = { order: Order; token: string };

export type CheckoutInput = {
    /** The phone identifies the customer; most of them have no email at all. The city is where the order is handed over. */
    customer: { name: string; phone: string; city: string; email?: string };
    items: { variant_id: number; quantity: number }[];
    /** Los paquetes surtidos: el precio lo pone la API con la cuenta del comprador. */
    packs: { product_id: number; units: number; sizes: { variant_id: number; quantity: number }[] }[];
    delivery_option_id?: number;
    delivery_note?: string;
};

/** Lo que el cliente debe en total, que es lo primero que quiere saber al
    entrar a sus pedidos. */
export type Debt = { balance: string; orders: number };

/** The order a customer found again, with the new key to it. */
export type FoundOrder = { id: number; token: string };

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

/** An order as «Mis pedidos» lists it, without the products of its own page. */
export type OrderCard = {
    id: number;
    code: string;
    status: OrderStatus;
    kind: OrderKind;
    total: string;
    paid: string;
    balance: string;
    currency: string;
    units: number;
    payment: Payment | null;
    placed_at: string;
    /** Cuándo la tienda entregó el pedido en mano, o null si todavía viene. */
    delivered_at: string | null;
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
