/** The JSON the Laravel Go API sends to the store. Money always arrives as a decimal string. */

export type Category = {
    id: number;
    section?: StoreSection;
    name: string;
    slug: string;
    products_count?: number;
};

/** Las líneas de la tienda: ropa, juguetes diminutos y Bazar USA comparten carrito y checkout. */
export type StoreSection = 'apparel' | 'toys' | 'bazar' | 'perfumes';

export type ProductCondition = 'new' | 'open_box' | 'used';

export type ProductCard = {
    id: number;
    section?: StoreSection;
    condition?: ProductCondition | null;
    /** La marca: viaja cuando el producto la tiene, y es lo que distingue a un perfume en «Todo». */
    brand?: string | null;
    /** Precio de referencia que se muestra tachado; solo llega cuando es mayor al precio ofrecido. */
    catalog_price?: string | null;
    slug: string;
    name: string;
    price: string;
    image: string | null;
    category: Category;
    in_stock: boolean;
    /** Si está activo, el producto se puede encargar por WhatsApp cuando no hay stock. */
    on_order: boolean;
    sizes: string[];
    /** La marca con tienda propia del producto; null es de la tienda general. */
    shop?: { name: string; slug: string; domain: string } | null;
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
    condition?: string;
    query: string;
    available?: string;
    sort?: string;
    section?: StoreSection;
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


export type PaymentMode = 'prepaid' | 'on_delivery';

export type PerfumeCard = {
    id: number;
    slug: string;
    name: string;
    brand: string | null;
    gender: string | null;
    fragrance_type: string | null;
    volume: string;
    catalog_price: string | null;
    price: string;
    image: string | null;
    category: Category;
    in_stock: boolean;
    on_order: boolean;
    stock: number;
    default_variant_id: number | null;
    can_negotiate: boolean;
};

export type Perfume = PerfumeCard & {
    description: string | null;
    images: { id: number; url: string }[];
    variants: { id: number; size: string; stock: number }[];
};

export type PerfumeConfig = {
    seller_name: string;
    whatsapp: string;
    allowed_cities: string[];
    allow_on_delivery: boolean;
    delivery_options: DeliveryOption[];
    brands: string[];
    genders: string[];
};

export type PerfumeCatalog = {
    config: PerfumeConfig;
    categories: Category[];
    category: Category | null;
    brands: string[];
    brand: string;
    gender: string;
    query: string;
    available?: string;
    sort?: string;
    products: PerfumeCard[];
    page: { current: number; last: number; total: number };
};

export type AgreementStatus = 'pending' | 'approved' | 'countered' | 'rejected' | 'redeemed' | 'expired' | 'cancelled';

export type AgreementItemView = {
    product_id: number;
    variant_id: number | null;
    slug: string;
    product_name: string;
    presentation: string;
    image: string | null;
    quantity: number;
    regular_unit_price: string;
    agreed_unit_price: string;
    subtotal: string;
};

export type AgreementView = {
    code: string;
    token?: string;
    status: AgreementStatus;
    source: string;
    auto_approved: boolean;
    redeemable: boolean;
    customer_name: string | null;
    original_total: string;
    proposed_total?: string;
    agreed_total?: string;
    discount_amount: string;
    seller_note?: string;
    expires_at?: string;
    items: AgreementItemView[];
};

export type OfferInput = {
    product_id: number;
    variant_id?: number;
    quantity: number;
    proposed_total: string;
    customer_name: string;
    customer_phone: string;
    note?: string;
};

export type PerfumeCheckoutInput = {
    customer: { name: string; phone: string; city: string; email?: string };
    items: { variant_id: number; quantity: number }[];
    agreement?: string;
    payment_mode: PaymentMode;
    delivery_option_id?: number;
    delivery_note?: string;
};

/** Un pedido de la tienda, o una deuda de antes que la tienda cargó a mano. */
export type OrderKind = 'store' | 'carryover';

export type Order = {
    id: number;
    code: string;
    section?: StoreSection;
    status: OrderStatus;
    kind: OrderKind;
    payment_mode?: PaymentMode;
    total: string;
    original_total?: string;
    discount_amount?: string;
    agreement_note?: string;
    /** Lo que el cliente ya abonó, y lo que todavía debe: se paga por partes. */
    paid: string;
    balance: string;
    /** El abono más chico que la tienda acepta ahora. Cero no pide mínimo. */
    min_payment: string;
    currency: string;
    customer: { name: string; phone: string; city: string; email: string };
    items: {
        product_name: string;
        /** De qué sección es el producto: decide cómo se dibuja sin foto y a dónde enlaza. */
        section?: StoreSection;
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
    section_whatsapp?: string;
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
    section?: StoreSection;
    status: OrderStatus;
    kind: OrderKind;
    payment_mode?: PaymentMode;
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

/* Salón de belleza. Es otro negocio dentro de la misma API: no vende productos
   sino horas de trabajo, así que no comparte tipos con el catálogo. Las horas
   viajan como minutos desde la medianoche y las fechas como «YYYY-MM-DD». */

export type SalonService = {
    id: number;
    name: string;
    category: string;
    description: string | null;
    image: string | null;
    duration_minutes: number;
    price: string;
    /** La seña que hay que pagar para reservar. «0» no pide ninguna. */
    deposit_amount: string;
};

export type SalonStylist = {
    id: number;
    name: string;
    specialty: string | null;
    color: string;
    /** Los servicios que hace; vacío es que hace todos. */
    service_ids?: number[];
};

export type SalonConfig = {
    name: string;
    address: string;
    whatsapp: string;
    services: SalonService[];
    stylists: SalonStylist[];
    slot_step_minutes: number;
    /** Hasta cuántos días adelante se puede reservar. */
    booking_days: number;
    /** El anticipo más chico con el que se reserva una hora. */
    min_deposit: string;
    /** Los paquetes que se muestran en el sitio y se reservan por WhatsApp. */
    packages: SalonPackagePublic[];
};

/** Un paquete público del salón, como viene en /api/salon/config. */
export type SalonPackagePublic = {
    id: number;
    name: string;
    description: string | null;
    image: string | null;
    price: string;
    person_price: string;
};

/** Un horario libre, con la especialista que lo atendería. */
export type SalonSlot = {
    start_min: number;
    end_min: number;
    stylist_id: number;
    start: string;
    end: string;
};

export type SalonAvailability = {
    date: string;
    total_duration: number;
    subtotal: string;
    deposit_required: string;
    services: SalonService[];
    slots: SalonSlot[];
};

export type SalonQR = {
    image: string | null;
    bank: string;
    holder: string;
    note: string;
};

export type SalonAppointmentItem = {
    name: string;
    duration_minutes: number;
    price: string;
};

export type SalonAppointment = {
    code: string;
    status: string;
    status_label: string;
    date: string;
    start: string;
    end: string;
    stylist_name: string;
    client_name: string;
    items: SalonAppointmentItem[];
    total: string;
    deposit_required: string;
    paid_amount: string;
    /** Mientras sea verdadero, la pantalla muestra el QR y el reloj de la seña. */
    needs_deposit: boolean;
    deposit_expires_at: string | null;
    deposit_in_review: boolean;
    rejection_reason: string | null;
    qr: SalonQR | null;
    whatsapp: string;
    salon_name: string;
    salon_address: string;
};

export type SalonBookingInput = {
    services: number[];
    stylist_id: number;
    date: string;
    start: string;
    name: string;
    phone: string;
    notes: string | null;
    source: string;
    campaign: string | null;
};

export type PlacedSalonAppointment = {
    appointment: SalonAppointment;
    token: string;
};

/* Sitio propio del salón (marielbeautyhousemakeup.asbel.dev): catálogo para
   mirar y reserva por WhatsApp. El contrato de /api/salon/catalog está en
   docs/beauty-catalog.md; los montos viajan como texto, como todo Decimal. */

export type Offer = {
    /** Precio de la oferta; el precio real del servicio o paquete queda al lado, tachado. */
    price: string;
    /** Rótulo corto de la promoción, como «Promo de enero». */
    label: string | null;
    /** Último día de la oferta, como «2027-01-31»; null no vence. */
    ends_at: string | null;
};

export type BeautyService = {
    id: number;
    name: string;
    category: string;
    description: string | null;
    image: string | null;
    duration_minutes: number;
    price: string;
    offer: Offer | null;
};

/** Un paquete del salón: un precio por la protagonista y otro por cada acompañante. */
export type BeautyPackage = {
    id: number;
    name: string;
    description: string | null;
    image: string | null;
    price: string;
    /** Lo que paga cada acompañante; «0» es que no se cobra por persona. */
    person_price: string;
    offer: Offer | null;
};

export type BeautyProduct = {
    id: number;
    name: string;
    brand: string;
    line: string | null;
    shade: string | null;
    category: string;
    image: string | null;
    price: string;
    offer: Offer | null;
};

export type BeautyCatalog = {
    salon: {
        name: string;
        address: string;
        /** Número de WhatsApp en dígitos, con país (59168499480). */
        whatsapp: string;
        instagram: string | null;
    };
    services: BeautyService[];
    packages: BeautyPackage[];
    products: BeautyProduct[];
};
