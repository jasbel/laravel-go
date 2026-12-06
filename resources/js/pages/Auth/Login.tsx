import { Form } from '@inertiajs/react';
import AuthLayout from '@/layouts/AuthLayout';
import { Button, Field, Input } from '@/components/ui';

export default function Login() {
    return (
        <AuthLayout>
            <h1 className="font-display text-2xl font-bold">Entrar al panel</h1>
            <p className="mt-1 mb-6 text-sm text-ink-soft">Catálogo, pedidos y verificación de pagos de la tienda.</p>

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
                        <label className="flex items-center gap-2 text-sm font-semibold">
                            <input type="checkbox" name="remember" className="size-4 accent-thread" />
                            Recordarme en este equipo
                        </label>
                        <Button type="submit" variant="primary" className="w-full" disabled={processing}>
                            {processing ? 'Entrando…' : 'Entrar'}
                        </Button>
                    </div>
                )}
            </Form>
        </AuthLayout>
    );
}
