// A row of mutually exclusive filters.
export default function Tabs<Key extends string>({ tabs, value, onChange }: Props<Key>) {
    return (
        <nav className="mb-2 flex gap-1 overflow-x-auto text-sm">
            {(Object.keys(tabs) as Key[]).map((key) => (
                <button
                    key={key}
                    type="button"
                    onClick={() => onChange(key)}
                    aria-pressed={value === key}
                    className={`shrink-0 rounded-full px-3 py-1 ${value === key ? 'bg-stone-900 text-white' : 'text-stone-600 hover:bg-stone-200'}`}
                >
                    {tabs[key]}
                </button>
            ))}
        </nav>
    );
}

interface Props<Key extends string> {
    tabs: Record<Key, string>;
    value: Key;
    onChange: (key: Key) => void;
}
