import type { StoreSection } from './types';

const cloths = [
    ['#3b5578', '#33496a'],
    ['#efe8da', '#e2d8c5'],
    ['#b86f4e', '#a5603f'],
    ['#8a9a7b', '#788a69'],
    ['#cdb995', '#b9a37d'],
    ['#4a4f57', '#3d4148'],
];

/** Un juguete diminuto sin foto: una cajita de regalo sobre lino, que no dice
    «prenda» y sirve para cualquier cosa que venda la sección de juguetes. */
function giftBox(cloth: string, shade: string): string {
    return `
            <rect x="82" y="176" width="136" height="118" rx="6" fill="${cloth}"/>
            <rect x="74" y="150" width="152" height="34" rx="5" fill="${shade}"/>
            <rect x="138" y="150" width="24" height="144" fill="var(--color-paper)" opacity="0.85"/>
            <path d="M150 150c-10-28-44-38-48-18s30 22 48 18Zm0 0c10-28 44-38 48-18s-30 22-48 18Z" fill="var(--color-paper)" opacity="0.85"/>
            <circle cx="122" cy="210" r="9" fill="var(--color-paper)" opacity="0.5"/>
            <circle cx="178" cy="240" r="7" fill="var(--color-paper)" opacity="0.5"/>
            <path d="M104 262l18-14M186 200l14 10" stroke="var(--color-paper)" stroke-width="4" stroke-linecap="round" opacity="0.45"/>`;
}

/** Un perfume sin foto: un frasco con tapa y etiqueta sobre lino. Comparte la
    paleta de las prendas, así que el catálogo sigue viéndose de una pieza. */
function perfumeBottle(cloth: string, shade: string): string {
    return `
            <rect x="128" y="84" width="44" height="34" rx="5" fill="${shade}"/>
            <rect x="137" y="116" width="26" height="38" fill="${shade}" opacity="0.75"/>
            <rect x="94" y="150" width="112" height="172" rx="12" fill="${cloth}"/>
            <rect x="102" y="188" width="96" height="126" rx="8" fill="${shade}" opacity="0.4"/>
            <rect x="103" y="160" width="10" height="124" rx="5" fill="var(--color-paper)" opacity="0.3"/>
            <rect x="108" y="206" width="84" height="66" rx="4" fill="var(--color-paper)" opacity="0.94"/>
            <rect x="124" y="224" width="52" height="5" rx="2.5" fill="${shade}"/>
            <rect x="133" y="238" width="34" height="4" rx="2" fill="${shade}" opacity="0.6"/>`;
}

/**
 * Draws a product that has no photo yet as its garment on linen, so the catalog keeps its shape.
 * Returns SVG markup of our own making, safe to inject as HTML.
 */
export function garment(name: string, kind: string, full = true, section?: StoreSection): string {
    const [cloth, shade] = cloths[[...name].reduce((sum, letter) => sum + (letter.codePointAt(0) ?? 0), 0) % cloths.length];

    // Lo que se dibuja lo decide la sección: es lo que el cliente reconoce
    // antes de leer el nombre. Sin sección es una prenda.
    let drawing: string;
    if (section === 'toys' || section === 'bazar') {
        drawing = giftBox(cloth, shade);
    } else if (section === 'perfumes') {
        drawing = perfumeBottle(cloth, shade);
    } else {
        drawing = kind.startsWith('pol')
            ? `
            <path d="M104 62 52 94l24 62 28-14v192h92V142l28 14 24-62-48-32q-50 40-100 0Z" fill="${cloth}"/>
            <path d="M104 62q50 40 100 0l-8 30q-42 30-84 0Z" fill="${shade}" opacity="0.5"/>
            <path d="M122 62q28 30 64 0" fill="none" stroke="var(--color-paper)" stroke-width="5" stroke-linecap="round"/>
            <path d="M52 94l24 62" stroke="${shade}" stroke-width="3"/>
            <path d="M248 94l-24 62" stroke="${shade}" stroke-width="3"/>`
            : `
            <path d="M100 64 54 98 30 262l46 8 26-128Z" fill="${shade}"/>
            <path d="M200 64 246 98 270 262l-46 8-26-128Z" fill="${shade}"/>
            <path d="M100 64q50 30 100 0l4 262q-54 18-108 0Z" fill="${cloth}"/>
            <path d="M100 64q50 30 100 0l-6 26q-44 22-88 0Z" fill="${shade}" opacity="0.55"/>
            <path d="M120 58 150 112 180 58q-15 20-30 20t-30-20Z" fill="var(--color-paper)"/>
            <path d="M120 58 150 112l-22-6Z" fill="var(--color-paper)" opacity="0.8"/>
            <path d="M180 58 150 112l22-6Z" fill="var(--color-paper)" opacity="0.8"/>
            <rect x="146" y="112" width="8" height="214" fill="${shade}" opacity="0.5"/>
            ${[134, 172, 210, 248, 286].map((y) => `<circle cx="150" cy="${y}" r="3.5" fill="var(--color-paper)"/>`).join('')}`;
    }

    return `<svg viewBox="0 0 300 400" preserveAspectRatio="xMidYMid ${full ? 'meet' : 'slice'}" aria-hidden="true" focusable="false">
        ${full ? '<rect width="300" height="400" fill="var(--color-linen)"/>' : ''}
        ${full ? '<ellipse cx="150" cy="352" rx="96" ry="12" fill="var(--color-ink)" opacity="0.07"/>' : ''}
        ${drawing}
    </svg>`;
}
