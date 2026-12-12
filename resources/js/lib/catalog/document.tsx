import { Document, Image, Page, StyleSheet, Text, View, pdf } from '@react-pdf/renderer';

import { money } from '@/lib/format';

/** Un producto del catálogo, con la foto ya convertida a un data URI. */
export type Line = {
    name: string;
    description: string | null;
    category: string;
    price: string;
    sizes: string[];
    stock: number;
    onOrder: boolean;
    image: string | null;
};

export type Catalog = {
    /** Minorista imprime el precio por unidad; mayorista, el de la docena. */
    wholesale: boolean;
    /** El cliente con quien se acordaron los precios, cuando el catálogo es suyo. */
    customer: string | null;
    /** Cuántos días valen los precios impresos. */
    days: number;
};

const colors = {
    thread: '#b5402e',
    denim: '#1d2a3a',
    ink: '#1f1b17',
    soft: '#63594e',
    line: '#ded4c6',
    paper: '#ffffff',
};

const styles = StyleSheet.create({
    page: { paddingVertical: 36, paddingHorizontal: 32, fontSize: 10, color: colors.ink },
    watermark: {
        position: 'absolute',
        top: '45%',
        left: 0,
        right: 0,
        textAlign: 'center',
        fontSize: 44,
        color: '#f0e9df',
        transform: 'rotate(-30deg)',
    },
    header: { borderBottomWidth: 1, borderBottomColor: colors.thread, paddingBottom: 10, marginBottom: 16 },
    store: { fontSize: 9, letterSpacing: 2, color: colors.thread },
    title: { fontSize: 22, marginTop: 4, color: colors.denim },
    meta: { marginTop: 6, color: colors.soft },
    line: { flexDirection: 'row', borderWidth: 1, borderColor: colors.line, padding: 10, marginBottom: 10 },
    photo: { width: 96, height: 96, marginRight: 12, objectFit: 'cover' },
    missing: {
        width: 96,
        height: 96,
        marginRight: 12,
        backgroundColor: '#f4eee4',
        justifyContent: 'center',
        alignItems: 'center',
        color: colors.soft,
        fontSize: 8,
    },
    body: { flex: 1 },
    name: { fontSize: 13, color: colors.denim },
    description: { marginTop: 4, color: colors.soft, lineHeight: 1.4 },
    price: { marginTop: 8, fontSize: 15, color: colors.thread },
    detail: { marginTop: 4, color: colors.soft },
    empty: { textAlign: 'center', color: colors.soft, paddingVertical: 40 },
    footer: {
        position: 'absolute',
        bottom: 18,
        left: 32,
        right: 32,
        textAlign: 'center',
        fontSize: 8,
        color: colors.soft,
    },
});

const longDate = new Intl.DateTimeFormat('es-BO', { day: 'numeric', month: 'long', year: 'numeric' });

/** Una prenda por encargo se sigue ofreciendo sin stock; el resto, no. */
function availability(item: Line): string {
    if (item.stock > 0) {
        return `${item.stock} ${item.stock === 1 ? 'disponible' : 'disponibles'}`;
    }

    return item.onOrder ? 'Bajo pedido' : 'Agotado';
}

function Sheet({ lines, catalog }: { lines: Line[]; catalog: Catalog }) {
    const today = new Date();
    const until = new Date(today);
    until.setDate(until.getDate() + catalog.days);

    const kind = catalog.wholesale ? 'Precios por docena' : 'Precios por unidad';

    return (
        <Document title="Catálogo Hilo" author="Hilo">
            <Page size="A4" style={styles.page}>
                <Text style={styles.watermark} fixed>
                    Hilo
                </Text>

                <View style={styles.header}>
                    <Text style={styles.store}>HILO · TALLER TEXTIL</Text>
                    <Text style={styles.title}>Catálogo</Text>
                    <Text style={styles.meta}>
                        {kind}
                        {catalog.customer ? ` para ${catalog.customer}` : ''} · {lines.length}{' '}
                        {lines.length === 1 ? 'producto' : 'productos'}
                    </Text>
                    <Text style={styles.meta}>
                        {longDate.format(today)} · precios válidos hasta el {longDate.format(until)}
                    </Text>
                </View>

                {lines.length === 0 ? (
                    <Text style={styles.empty}>No hay productos en este catálogo.</Text>
                ) : (
                    lines.map((item, index) => (
                        <View key={index} style={styles.line} wrap={false}>
                            {item.image ? (
                                <Image src={item.image} style={styles.photo} />
                            ) : (
                                <View style={styles.missing}>
                                    <Text>Sin foto</Text>
                                </View>
                            )}

                            <View style={styles.body}>
                                <Text style={styles.name}>{item.name}</Text>
                                {item.description ? <Text style={styles.description}>{item.description}</Text> : null}
                                <Text style={styles.price}>
                                    {money(item.price)}
                                    {catalog.wholesale ? ' la docena' : ''}
                                </Text>
                                <Text style={styles.detail}>
                                    {item.category}
                                    {item.sizes.length > 0 ? ` · Tallas ${item.sizes.join(', ')}` : ''}
                                </Text>
                                <Text style={styles.detail}>{availability(item)}</Text>
                            </View>
                        </View>
                    ))
                )}

                <Text
                    style={styles.footer}
                    fixed
                    render={({ pageNumber, totalPages }) =>
                        `Hilo · pedidos por WhatsApp · página ${pageNumber} de ${totalPages}`
                    }
                />
            </Page>
        </Document>
    );
}

/** Escribe el catálogo y lo baja al teléfono, de donde se comparte por WhatsApp. */
export async function download(lines: Line[], catalog: Catalog): Promise<void> {
    const blob = await pdf(<Sheet lines={lines} catalog={catalog} />).toBlob();
    const url = URL.createObjectURL(blob);

    const link = document.createElement('a');
    link.href = url;
    link.download = `catalogo-hilo-${new Date().toISOString().slice(0, 10)}.pdf`;
    link.click();

    // Safari sigue leyendo el blob después del clic, así que la dirección se
    // suelta cuando la descarga ya arrancó.
    setTimeout(() => URL.revokeObjectURL(url), 10_000);
}
