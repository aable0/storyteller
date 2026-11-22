// Class lists shared by several ui/ components. Written out in full, so
// Tailwind finds every class in the source (it can't see names built at
// runtime). Each list sets every property once: two classes for the same
// property (e.g. text-base and text-story) would be decided by the order
// of Tailwind's CSS, not by the order in the class attribute.

const fieldFrame =
	'block w-full rounded-control border border-field bg-canvas text-ink placeholder:text-muted focus:border-accent focus:outline-none focus:ring-1 focus:ring-accent aria-[invalid=true]:border-danger aria-[invalid=true]:focus:border-danger aria-[invalid=true]:focus:ring-danger disabled:cursor-not-allowed disabled:opacity-50';

/** Text inputs and text areas: a dark box with a visible edge (3:1), sage when focused. */
export const fieldClass = `${fieldFrame} px-3 py-2.5 text-base`;

/** Story text boxes (TextArea and TextField `serif`): the serif story font at the story size. */
export const storyFieldClass = `${fieldFrame} px-3 py-2.5 font-serif text-story`;

/** Selects: room for the arrow on the right. */
export const selectClass = `${fieldFrame} min-h-11 py-2 pl-3 pr-9 text-base`;
