// The article's paragraphs, as Reader view numbered them on the server:
// paragraph n is the block marked data-paragraph="n", and is at index n here.
export function paragraphsOf(content: HTMLElement): HTMLElement[] {
    return [...content.querySelectorAll<HTMLElement>('[data-paragraph]')];
}
