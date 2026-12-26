import AppLayout from '@/layouts/AppLayout';
import { Card, EmptyState, PageHeader } from '@/components/ui';
import { CorrectionEntry } from '@/components/SalonCorrections';
import type { AuditLog } from '@/types';

export default function Index({ corrections }: { corrections: AuditLog[] }) {
    return (
        <AppLayout title="Correcciones">
            <PageHeader
                title="Correcciones"
                description="Cada atención cobrada que se corrigió: quién lo hizo, cuándo, desde dónde, por qué y qué cambió."
            />

            {corrections.length === 0 ? (
                <EmptyState
                    title="Nadie corrigió nada todavía"
                    hint="Cuando alguien corrija una atención cobrada, aparece aquí."
                />
            ) : (
                <Card>
                    <ul className="divide-y divide-ink/10">
                        {corrections.map((log) => (
                            <li key={log.id}>
                                <CorrectionEntry log={log} showSubject />
                            </li>
                        ))}
                    </ul>
                </Card>
            )}
        </AppLayout>
    );
}
