export interface SharedProps {
    name: string;
    user: { name: string; email: string } | null;
    [key: string]: unknown;
}
