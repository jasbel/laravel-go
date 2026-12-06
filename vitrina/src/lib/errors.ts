/** A failure to reach the API, or one the API answered with an error status. */
export class ApiError extends Error {
    constructor(
        public status: number,
        message: string,
        /** Messages per field, as the API reports failed validation. */
        public errors: Record<string, string[]> = {},
    ) {
        super(message);
        this.name = 'ApiError';
    }
}
