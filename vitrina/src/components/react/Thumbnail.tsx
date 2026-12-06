import { garment } from '../../lib/garment';

/** A product's photo in a cart line, or its drawn garment when there is none. */
export default function Thumbnail({ image, name, kind = '', className = '' }: { image: string | null; name: string; kind?: string; className?: string }) {
    if (image) {
        return <img src={image} alt={name} className={`bg-linen object-cover ${className}`} />;
    }

    return (
        <span
            role="img"
            aria-label={name}
            className={`block overflow-hidden bg-linen [&>svg]:h-full [&>svg]:w-full ${className}`}
            dangerouslySetInnerHTML={{ __html: garment(name, kind, false) }}
        />
    );
}
