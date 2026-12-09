export interface SharedProps {
    name: string;
    user: { name: string; email: string; developer: boolean } | null;
    [key: string]: unknown;
}
