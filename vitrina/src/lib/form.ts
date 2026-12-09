import { ApiError } from './errors';

/** What went wrong with a form: one message, plus whatever each field says. */
export type Problem = { message: string; fields: Record<string, string> };

export const noProblem: Problem = { message: '', fields: {} };

/**
 * problemOf turns an error from the API into what a form shows. Field errors
 * whose name the form doesn't know (a product that ran out of stock, say) are
 * joined into the general message instead of being swallowed.
 *
 * `prefix` strips the name of a nested object, so `customer.email` lands on the
 * form's own `email` field.
 */
export function problemOf(error: unknown, fallback: string, prefix = ''): Problem {
    if (!(error instanceof ApiError)) {
        return { ...noProblem, message: fallback };
    }

    const fields: Record<string, string> = {};
    const rest: string[] = [];

    for (const [name, messages] of Object.entries(error.errors)) {
        if (prefix && !name.startsWith(prefix)) {
            rest.push(messages[0]);
            continue;
        }
        fields[name.slice(prefix.length)] = messages[0];
    }

    return { message: rest.length > 0 ? rest.join(' ') : error.message, fields };
}

/** text reads one field of a submitted form, trimmed. */
export function text(data: FormData, name: string): string {
    return String(data.get(name) ?? '').trim();
}
