import type { ButtonHTMLAttributes } from 'react';

const looks = {
    primary: 'rounded-md border border-stone-300 bg-white px-4 py-2 text-sm hover:bg-stone-100 disabled:opacity-60',
    solid: 'rounded-md bg-stone-900 px-4 py-2 text-white disabled:opacity-60',
    quiet: 'text-sm text-stone-500 hover:text-red-700',
    link: 'text-sm text-stone-500 underline hover:text-stone-900',
};

interface Props extends ButtonHTMLAttributes<HTMLButtonElement> {
    look?: keyof typeof looks;
}

export default function Button({ look = 'primary', className = '', type = 'button', ...props }: Props) {
    return <button type={type} className={`self-start ${looks[look]} ${className}`} {...props} />;
}
