import Field from './Field';

type Props = {
    /** Where the store delivers, as the API listed it. */
    cities: string[];
    error?: string;
    value?: string;
};

/**
 * The customer's city, chosen from the list the API validates against. If that
 * list couldn't be read, the field takes typed text instead of leaving the
 * customer with an empty menu and no way forward.
 */
export default function CityField({ cities, error, value = '' }: Props) {
    return (
        <Field label="Ciudad" name="city" error={error}>
            {cities.length > 0 ? (
                <select className="input" name="city" required defaultValue={value}>
                    <option value="" disabled>
                        Elige tu ciudad
                    </option>
                    {cities.map((city) => (
                        <option key={city} value={city}>
                            {city}
                        </option>
                    ))}
                </select>
            ) : (
                <input className="input" name="city" required defaultValue={value} placeholder="La Paz" />
            )}
        </Field>
    );
}
