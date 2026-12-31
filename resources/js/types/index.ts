export type AdminScope = 'all' | 'apparel' | 'toys' | 'bazar' | 'perfumes' | 'salon' | 'salon_cashier';

export type StoreSection = 'apparel' | 'toys' | 'bazar' | 'perfumes' | 'salon';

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
    /** La marca con tienda propia que lo vende; null es un producto de la tienda general. */
    shop_id?: number | null;
    shop?: Shop | null;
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
    qr_reference: string | null;
    qr_payload: string | null;
    qr_cancelled_at: string | null;
    qr_collected_at: string | null;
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
    /** La tienda de marca donde se hizo; null es la tienda general. */
    shop_id?: number | null;
    shop?: Shop | null;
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

/* Salón de belleza. Es un negocio aparte: no comparte productos ni pedidos con
   la tienda, sino servicios, especialistas, citas y caja propia. Las horas viajan
   como minutos desde la medianoche y las fechas como texto «YYYY-MM-DD». */

export type SalonService = {
    id: number;
    name: string;
    category: string;
    description: string | null;
    image_path: string | null;
    duration_minutes: number;
    price: string;
    /** La seña que la vitrina pide para reservar. «0» no pide ninguna. */
    deposit_amount: string;
    material_cost: string;
    /** Manda sobre el porcentaje de la especialista cuando el servicio paga distinto. */
    default_commission_rate: string | null;
    /** Lo mismo en bolivianos fijos; va uno u otro. */
    default_commission_amount: string | null;
    active: boolean;
    public: boolean;
    sort_order: number;
    created_at: string;
    updated_at: string;
    image_url?: string | null;
};

export type SalonStylistHours = {
    id: number;
    stylist_id: number;
    /** 0 es domingo y 6 es sábado, como lo guarda la base. */
    weekday: number;
    start_min: number;
    end_min: number;
    break_start_min: number | null;
    break_end_min: number | null;
    active: boolean;
};

export type SalonStylist = {
    id: number;
    name: string;
    phone: string | null;
    specialty: string | null;
    color: string;
    commission_rate: string;
    active: boolean;
    accepts_online_booking: boolean;
    created_at: string;
    updated_at: string;
    hours?: SalonStylistHours[];
    /** Lo que hace; sin lista hace todo. */
    services?: SalonStylistService[];
};

export type SalonStylistService = {
    id: number;
    stylist_id: number;
    service_id: number;
    commission_rate: string | null;
    commission_amount: string | null;
};

/** Un rato en que no se atiende. Sin especialista cierra todo el salón. */
export type SalonBlock = {
    id: number;
    stylist_id: number | null;
    block_date: string;
    start_min: number | null;
    end_min: number | null;
    reason: string | null;
    created_at: string | null;
    stylist?: SalonStylist;
};

export type SalonClient = {
    id: number;
    name: string;
    phone: string;
    notes: string | null;
    first_source: string;
    visits_count: number;
    no_shows_count: number;
    last_visit_at: string | null;
    created_at: string;
    updated_at: string;
};

export type SalonAppointmentStatus =
    | 'pending_deposit'
    | 'pending'
    | 'confirmed'
    | 'in_progress'
    | 'completed'
    | 'no_show'
    | 'cancelled'
    | 'expired';

export type SalonSource = 'tiktok' | 'facebook' | 'instagram' | 'whatsapp' | 'walkin' | 'repeat' | 'other';

/** Efectivo o banco: es lo que separa la caja del arqueo diario. */
export type SalonMethod = 'cash' | 'qr' | 'transfer' | 'card';

export type SalonPaymentStatus = 'review' | 'paid' | 'rejected';

export type SalonPayment = {
    id: number;
    appointment_id: number;
    amount: string;
    method: SalonMethod;
    is_deposit: boolean;
    status: SalonPaymentStatus;
    reference_note: string | null;
    rejection_reason: string | null;
    /** Con qué día de caja entra el ingreso. */
    paid_date: string;
    paid_at: string | null;
    reviewed_by_id: number | null;
    created_by_id: number | null;
    created_at: string;
    appointment?: SalonAppointment;
    reviewed_by?: User;
    created_by?: User;
};

export type SalonAppointmentItem = {
    id: number;
    appointment_id: number;
    service_id: number | null;
    stylist_id: number;
    service_name: string;
    duration_minutes: number;
    list_price: string;
    discount_amount: string;
    net_price: string;
    material_cost: string;
    commission_rate: string;
    /** La comisión ya congelada en bolivianos, para que un balance pasado cuadre. */
    commission_amount: string;
    payout_id: number | null;
    /** Une la línea de la principal con las de sus asistentes. */
    line_group: number;
    is_assistant: boolean;
    is_model: boolean;
    commission_fixed: string | null;
    created_at: string | null;
    service?: SalonService;
    stylist?: SalonStylist;
};

export type SalonOuting = {
    id: number;
    outing_date: string;
    from_min: number;
    to_min: number;
    address: string;
    appointment_id: number | null;
    package_booking_id: number | null;
    stylists?: { id: number; stylist_id: number; stylist?: SalonStylist }[];
    appointment?: SalonAppointment;
    package_booking?: SalonPackageBooking;
};

export type SalonAppointment = {
    /** Existe cuando la cita es a domicilio. */
    outing?: SalonOuting;
    id: number;
    code: string;
    client_id: number | null;
    client_name: string;
    client_phone: string;
    stylist_id: number;
    appointment_date: string;
    start_min: number;
    end_min: number;
    status: SalonAppointmentStatus;
    source: SalonSource;
    campaign: string | null;
    deposit_required: string;
    deposit_expires_at: string | null;
    subtotal: string;
    discount_amount: string;
    discount_reason: string | null;
    total: string;
    paid_amount: string;
    refunded_amount: string;
    notes: string | null;
    package_booking_id: number | null;
    person_label: string | null;
    completed_at: string | null;
    cancelled_at: string | null;
    created_at: string;
    updated_at: string;
    client?: SalonClient;
    stylist?: SalonStylist;
    items?: SalonAppointmentItem[];
    payments?: SalonPayment[];
};

export type SalonPayoutKind = 'commission' | 'advance';

export type SalonPayout = {
    id: number;
    stylist_id: number;
    payout_date: string;
    period_from: string | null;
    period_to: string | null;
    kind: SalonPayoutKind;
    amount: string;
    method: SalonMethod;
    note: string | null;
    created_by_id: number | null;
    created_at: string;
    stylist?: SalonStylist;
};

export type SalonExpense = {
    id: number;
    expense_date: string;
    category: string;
    description: string;
    amount: string;
    method: SalonMethod;
    /** Ruta del recibo en el disco privado: solo dice si hay foto, se mira por su ruta del panel. */
    receipt_path: string | null;
    created_by_id: number | null;
    created_at: string;
    created_by?: User;
};

/** Lo que cada especialista ganó y lo que el salón le debe: el saldo es histórico. */
export type SalonCommissionRow = {
    stylist: SalonStylist;
    services: number;
    sold: string;
    earned: string;
    paid: string;
    earned_total: string;
    paid_total: string;
    balance: string;
    unsettled: string;
    product_sales: string;
    sale_earned: string;
    models: number;
    previous: string;
    advances: string;
    due: string;
};

/** Una línea de desglose del balance: cuántas veces salió y cuánto suma. */
export type SalonReportLine = {
    label: string;
    count: number;
    amount: string;
};

/** La contabilidad del salón para un día o rango: lo vendido, el flujo de caja y la utilidad. */
export type SalonReport = {
    from: string;
    to: string;
    gross_sales: string;
    total_discounts: string;
    net_sales: string;
    discounts_by_reason: SalonReportLine[];
    completed: number;
    /** Ventas de productos sin atención. */
    counter_sales: number;
    /** Lo vendido del estante, en atenciones y en mostrador. */
    product_sales: string;
    /** Lo que costó lo vendido y el tinte gastado en servicios. «0» para la cajera. */
    sold_cost: string;
    dye_cost: string;
    cash_in: string;
    qr_in: string;
    transfer_in: string;
    card_in: string;
    bank_in: string;
    operating_expenses: string;
    expenses_by_category: SalonReportLine[];
    stylist_payouts: string;
    cash_out: string;
    bank_out: string;
    commissions_generated: string;
    commissions_by_stylist: SalonReportLine[];
    refunds: string;
    retained_deposits: string;
    rentals: string;
    deposits_in: string;
    deposits_out: string;
    retained_rentals: string;
    by_cashier: SalonReportLine[];
    net_profit: string;
    sources: SalonReportLine[];
    campaigns: SalonReportLine[];
};

/** Una clienta atendida y cobrada en el período, como sale en la planilla. */
export type SalonAttendance = {
    id: number;
    /** Una venta de mostrador no tiene servicios ni ficha de cita. */
    kind: 'appointment' | 'sale';
    code: string;
    date: string;
    time: string;
    client_name: string;
    client_phone: string;
    services: string;
    specialists: string;
    subtotal: string;
    /** La parte del subtotal que fue de productos vendidos. */
    products: string;
    discount: string;
    discount_reason: string;
    total: string;
    paid: string;
    balance: string;
    payments: string;
    commission: string;
    source: string;
    campaign: string;
    /** Cuántas veces se corrigió después de cobrarla. */
    corrections: number;
};

export type SalonCashClosure = {
    id: number;
    closure_date: string;
    opening_cash: string;
    expected_cash: string;
    counted_cash: string;
    cash_difference: string;
    gross_sales: string;
    total_discounts: string;
    net_sales: string;
    cash_in: string;
    bank_in: string;
    cash_out: string;
    bank_out: string;
    commissions_generated: string;
    net_profit: string;
    notes: string | null;
    closed_by_id: number | null;
    closed_at: string | null;
    /** Cuándo se corrigió algo de este día después de cerrarlo. */
    stale_at: string | null;
};

export type SalonSettings = {
    name: string;
    address: string;
    whatsapp: string;
    /** El QR bancario propio del salón, en el disco público. */
    qr_image_path: string;
    qr_bank: string;
    qr_holder: string;
    qr_note: string;
    /** Cada cuántos minutos la vitrina ofrece un horario: 15 o 30. */
    slot_step_minutes: number;
    deposit_hold_minutes: number;
    /** Si la comisión se calcula sobre lo cobrado o sobre el precio de lista. */
    commission_base: 'net' | 'gross';
    /** El anticipo más chico con el que se agenda una cita. */
    min_deposit: string;
    model_commission: string;
    /** 0 es domingo. */
    pay_week_start: number;
    whatsapp_group: string;
};

/** Una caja de un negocio: la de una sección (section) o la de un negocio creado a mano (section null). */
export type CashRegister = {
    id: number;
    name: string;
    section: string | null;
    enabled: boolean;
    created_at: string;
    updated_at: string;
};

/** Lo que el menú del panel necesita para abrir una caja prendida. */
export type CashLink = { id: number; name: string; section: string | null; href: string };

export type CashMovement = {
    id: number;
    cash_register_id: number;
    movement_date: string;
    direction: 'in' | 'out';
    category: string;
    description: string;
    amount: string;
    method: string;
    receipt_path: string | null;
    created_by?: User | null;
    created_at: string;
};

export type CashClosure = {
    id: number;
    closure_date: string;
    opening_cash: string;
    expected_cash: string;
    counted_cash: string;
    cash_difference: string;
    cash_in: string;
    bank_in: string;
    cash_out: string;
    bank_out: string;
    notes: string | null;
    closed_at: string | null;
};

export type CashReport = {
    from: string;
    to: string;
    order_payments: string;
    order_payment_count: number;
    payments_by_kind: SalonReportLine[];
    manual_in: string;
    manual_out: string;
    income_by_category: SalonReportLine[];
    expense_by_category: SalonReportLine[];
    cash_in: string;
    bank_in: string;
    cash_out: string;
    bank_out: string;
    net_flow: string;
};

/** Una marca con tienda propia: su dominio muestra solo sus productos. */
export type Shop = {
    id: number;
    name: string;
    slug: string;
    domain: string;
    tagline: string | null;
    logo_path: string | null;
    logo_url?: string | null;
    accent_color: string | null;
    dark_color: string | null;
    active: boolean;
    products_count?: number;
};

/** Una línea de la bitácora: quién corrigió qué, desde dónde y por qué. */
export type AuditLog = {
    id: number;
    user_id: number | null;
    user_name: string;
    user_email: string;
    user_scope: string | null;
    action: string;
    subject_type: string;
    subject_id: number;
    subject_label: string;
    reason: string;
    /** JSON con cómo estaba antes y cómo quedó. */
    before: string;
    after: string;
    ip_address: string | null;
    user_agent: string | null;
    created_at: string;
};

/** Una atención como la guarda la bitácora. */
export type SalonSnapshot = {
    subtotal: string;
    discount: string;
    discount_reason: string;
    total: string;
    paid: string;
    notes: string;
    items: {
        service: string;
        stylist: string;
        price: string;
        net_price: string;
        commission_rate: string;
        commission: string;
    }[];
    payments: { id: number; method: SalonMethod; amount: string; paid_date: string }[];
    /** Las correcciones de antes del inventario no los traen. */
    dye?: SalonSnapshotProduct[];
    sold?: SalonSnapshotProduct[];
};

export type SalonSnapshotProduct = { product: string; quantity: string; unit: SalonProduct['unit']; amount: string };

/** Un producto del inventario del salón. El stock va en la unidad en que se gasta (gramos para el tinte). */
export type SalonProduct = {
    id: number;
    category: string;
    brand: string;
    line: string | null;
    shade: string | null;
    name: string;
    unit: 'g' | 'ml' | 'u';
    /** Cuánto trae un envase en la unidad del stock: 60 g un tubo. */
    package_size: string;
    /** «0» para la cajera, que no ve costos. */
    package_cost: string;
    package_price: string;
    sellable: boolean;
    stock: string;
    min_stock: string;
    active: boolean;
    commission_kind: 'percent' | 'amount' | null;
    commission_value: string;
    image_path: string | null;
    created_at: string;
    updated_at: string;
};

export type SalonServiceProduct = { id: number; service_id: number; product_id: number; quantity: string };

export type SalonRefund = {
    id: number;
    amount: string;
    method: SalonMethod;
    reason: string;
    refund_date: string;
    created_at: string;
    created_by?: User;
};

export type SalonUsageRow = {
    stylist: string;
    product: string;
    unit: SalonProduct['unit'];
    used: string;
    excess: string;
    excess_cost: string;
};

export type SalonStockKind = 'purchase' | 'use' | 'sale' | 'adjust';

export type SalonStockMovement = {
    id: number;
    product_id: number;
    movement_date: string;
    kind: SalonStockKind;
    /** Con signo: lo que entra suma, lo que se gasta resta. */
    quantity: string;
    unit_cost: string;
    appointment_id: number | null;
    expense_id: number | null;
    sale_id: number | null;
    /** A cuánto se vendió, cuando salió como venta. */
    amount: string;
    note: string | null;
    created_by_id: number | null;
    created_at: string;
    stylist_id: number | null;
    commission_amount: string;
    expected_quantity: string | null;
    stylist?: SalonStylist;
    product?: SalonProduct;
    appointment?: SalonAppointment;
    created_by?: User;
};

/** Una venta de mostrador: productos que la clienta se lleva sin atenderse. */
export type SalonSale = {
    id: number;
    sale_date: string;
    client_id: number | null;
    client_name: string | null;
    total: string;
    notes: string | null;
    created_at: string;
    lines?: SalonStockMovement[];
    payments?: { id: number; amount: string; method: SalonMethod; paid_date: string }[];
};

export type SalonPackageService = { id: number; package_id: number; service_id: number; for_companion: boolean };

export type SalonPackageCommission = {
    id: number;
    package_id: number;
    service_id: number;
    stylist_id: number;
    amount: string;
};

export type SalonPackage = {
    id: number;
    name: string;
    description: string | null;
    base_price: string;
    person_price: string;
    active: boolean;
    public: boolean;
    image_url?: string | null;
    services?: SalonPackageService[];
    commissions?: SalonPackageCommission[];
};

export type SalonPackageLine = {
    id: number;
    person: string;
    service_id: number | null;
    service_name: string;
    price: string;
    is_extra: boolean;
    appointment_id: number | null;
};

export type SalonPackagePayment = {
    id: number;
    amount: string;
    method: SalonMethod;
    is_refund: boolean;
    note: string | null;
    paid_date: string;
    created_by?: { name: string };
};

export type SalonPackageBooking = {
    id: number;
    code: string;
    package_name: string;
    client_name: string;
    client_phone: string;
    event_date: string;
    companions: number;
    total: string;
    paid_amount: string;
    refunded_amount: string;
    balance: string;
    status: 'booked' | 'cancelled';
    notes: string | null;
    lines?: SalonPackageLine[];
    payments?: SalonPackagePayment[];
    appointments?: SalonAppointment[];
};

export type SalonRentalItem = {
    id: number;
    name: string;
    category: string;
    description: string | null;
    image_url: string | null;
    price: string;
    /** Garantía que se sugiere pedir al entregar. */
    deposit: string;
    units: number;
    active: boolean;
};

export type SalonRentalStatus = 'reserved' | 'delivered' | 'returned' | 'cancelled';

export type SalonRentalLine = {
    id: number;
    item_id: number | null;
    item_name: string;
    quantity: number;
    price: string;
};

export type SalonRentalPayment = {
    id: number;
    kind: 'rent' | 'refund' | 'deposit_in' | 'deposit_out';
    amount: string;
    method: SalonMethod;
    note: string | null;
    paid_date: string;
    created_by?: { name: string };
};

export type SalonRental = {
    id: number;
    code: string;
    client_name: string;
    client_phone: string;
    pickup_date: string;
    due_date: string;
    delivered_date: string | null;
    returned_date: string | null;
    status: SalonRentalStatus;
    total: string;
    paid_amount: string;
    refunded_amount: string;
    balance: string;
    late: boolean;
    deposit_received: string;
    deposit_returned: string;
    retained_amount: string;
    retained_reason: string | null;
    notes: string | null;
    lines?: SalonRentalLine[];
    payments?: SalonRentalPayment[];
};

export type SalonNoticeAppointment = SalonAppointment & { moved_from?: SalonStylist };

export type SalonNotices = {
    tomorrow: string;
    new_bookings: SalonNoticeAppointment[];
    vouchers: SalonPayment[];
    reminders: SalonNoticeAppointment[];
    stylists: SalonNoticeAppointment[];
    released: SalonNoticeAppointment[];
};
