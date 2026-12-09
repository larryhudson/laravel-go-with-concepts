// Keep in step with blocks in concepts/reader/reader.go.
const paragraphSelector = 'p, h1, h2, h3, h4, h5, h6, li, blockquote, pre, div, figcaption, td, th, dd, dt';

// The article's paragraphs as Reader view numbers them on the server: the
// innermost non-empty blocks, in reading order.
export function paragraphsOf(content: HTMLElement): HTMLElement[] {
    return [...content.querySelectorAll<HTMLElement>(paragraphSelector)].filter(
        (block) => !block.querySelector(paragraphSelector) && block.textContent?.trim(),
    );
}
