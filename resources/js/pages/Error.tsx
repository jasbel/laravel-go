import { Form, Head } from '@inertiajs/react';

export default function Error({ error }: { error: { status: number; message: string } }) {
    const reasons: Record<number, string> = {
        403: 'No tienes permiso para ver esta página.',
        404: 'La página que buscas no existe o se movió.',
        419: 'La página expiró. Recarga y vuelve a intentar.',
        500: 'Algo falló de nuestro lado.',
    };

    return (
        <div className="grain flex min-h-screen items-center justify-center bg-denim px-6 text-paper">
            <Head title={`${error.status} · Hilo`} />
            <main className="relative z-10 max-w-md border border-paper/20 bg-paper p-10 text-ink">
                <span className="tag text-thread-dark">{error.status}</span>
                <h1 className="mt-4 font-display text-4xl font-bold tracking-tight">{error.message}</h1>
                <p className="mt-3 text-sm text-ink-soft">
                    {reasons[error.status] ?? 'Vuelve al panel para continuar.'}
                </p>
                <a
                    href="/"
                    className="mt-6 inline-block text-sm font-semibold text-thread-dark underline decoration-thread/50 underline-offset-4"
                >
                    Ir al panel
                </a>
                {error.status === 403 && (
                    <Form action="/logout" method="post" className="mt-3">
                        <button
                            type="submit"
                            className="text-sm font-semibold text-thread-dark underline decoration-thread/50 underline-offset-4"
                        >
                            Cerrar sesión y entrar con otra cuenta
                        </button>
                    </Form>
                )}
            </main>
        </div>
    );
}
