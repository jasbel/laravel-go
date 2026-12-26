import { Form, usePage } from '@inertiajs/react';
import AuthLayout from '@/layouts/AuthLayout';
import { Button, Field, Input } from '@/components/ui';

export default function Login() {
    const salon = usePage().props.salonHost ?? false;

    return (
        <AuthLayout>
            <h1 className="font-display text-2xl font-bold">Entrar al panel</h1>
            <p className="mt-1 mb-6 text-sm text-ink-soft">
                {salon
                    ? 'Agenda, caja e inventario del salón.'
                    : 'Catálogo, pedidos y verificación de pagos de la tienda.'}
            </p>

            <Form action="/login" method="post">
                {({ errors, processing }) => (
                    <div className="space-y-4">
                        <Field label="Correo" error={errors.email}>
                            <Input
                                type="email"
                                name="email"
                                required
                                autoComplete="username"
                                autoFocus
                                placeholder="admin@hilo.test"
                            />
                        </Field>
                        <Field label="Contraseña" error={errors.password}>
                            <Input
                                type="password"
                                name="password"
                                required
                                autoComplete="current-password"
                                placeholder="••••••••"
                            />
                        </Field>
                        <p className="text-xs text-ink-soft">
                            La sesión dura 5 días y se renueva cada vez que usas el panel.
                        </p>
                        <Button type="submit" variant="primary" className="w-full" disabled={processing}>
                            {processing ? 'Entrando…' : 'Entrar'}
                        </Button>
                    </div>
                )}
            </Form>
        </AuthLayout>
    );
}
