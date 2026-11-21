// Adds DOM matchers like toBeInTheDocument() and toHaveFocus() to expect().
import '@testing-library/jest-dom/vitest';

// jsdom has no matchMedia (Svelte's MediaQuery needs it). Tests run as
// a phone: no media query matches. A test can replace it to try others.
if (!window.matchMedia) {
	window.matchMedia = (query: string) =>
		({
			matches: false,
			media: query,
			onchange: null,
			addEventListener: () => {},
			removeEventListener: () => {},
			addListener: () => {},
			removeListener: () => {},
			dispatchEvent: () => false
		}) as MediaQueryList;
}
