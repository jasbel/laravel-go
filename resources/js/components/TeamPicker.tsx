import type { SalonStylist } from '@/types';

/** Las especialistas que van a domicilio. La primera marcada encabeza la cita. */
export default function TeamPicker({
    stylists,
    team,
    onChange,
}: {
    stylists: SalonStylist[];
    team: number[];
    onChange: (team: number[]) => void;
}) {
    return (
        <div className="flex flex-wrap gap-2">
            {stylists.map((stylist) => {
                const active = team.includes(stylist.id);

                return (
                    <button
                        key={stylist.id}
                        type="button"
                        aria-pressed={active}
                        onClick={() =>
                            onChange(active ? team.filter((id) => id !== stylist.id) : [...team, stylist.id])
                        }
                        className={`min-h-11 border px-3 py-2 text-sm font-semibold ${
                            active ? 'border-denim bg-denim text-paper' : 'border-ink/25 text-ink hover:border-ink'
                        }`}
                    >
                        {stylist.name}
                    </button>
                );
            })}
            {team.map((id, index) => (
                <input key={id} type="hidden" name={`team[${index}]`} value={id} />
            ))}
        </div>
    );
}
