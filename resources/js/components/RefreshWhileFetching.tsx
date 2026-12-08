import { usePoll } from '@inertiajs/react';

// Mounted only while something is being made, so polling stops by itself.
export default function RefreshWhileFetching({ only }: { only?: string[] }) {
    usePoll(2000, only ? { only } : {});

    return null;
}
