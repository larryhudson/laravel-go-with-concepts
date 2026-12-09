export interface Progress {
    paragraph: number;
    // How far into the paragraph, in thousandths.
    within: number;
    percent: number;
    finishedAt: string | null;
    updatedAt: string;
}

export type Place = Pick<Progress, 'paragraph' | 'within' | 'percent'>;
