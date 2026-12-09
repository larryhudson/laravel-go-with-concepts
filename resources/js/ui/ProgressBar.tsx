// A thin bar filled to percent. Its size and position come from className.
export default function ProgressBar({ percent, className = 'h-1 w-24 rounded-full' }: Props) {
    return (
        <span className={`block overflow-hidden bg-stone-200 ${className}`} aria-hidden>
            <span className="block h-full bg-stone-700 transition-[width]" style={{ width: `${percent}%` }} />
        </span>
    );
}

interface Props {
    percent: number;
    className?: string;
}
