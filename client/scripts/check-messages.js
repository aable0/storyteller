// Checks that messages/en.json and messages/tr.json have exactly the
// same keys and no empty texts (plural variants included). Run by `npm run lint`.
//
// Paraglide quietly falls back to English when a Turkish text is missing,
// so without this check a forgotten translation would only be noticed
// by someone reading the Turkish interface.

import { readFileSync } from 'node:fs';

const locales = ['en', 'tr'];

// A message is either a plain text, or (for plurals) a list of variants
// whose `match` maps each case (e.g. "countPlural=one") to a text.
// Returns every text in it; an empty list counts as empty.
function texts(value) {
	if (typeof value === 'string') return [value];
	if (!Array.isArray(value) || value.length === 0) return [''];
	return value.flatMap((variant) => {
		const match = variant?.match;
		const list = match && typeof match === 'object' ? Object.values(match) : [];
		return list.length > 0 ? list : [''];
	});
}
const keys = {};
let problems = 0;

for (const locale of locales) {
	const messages = JSON.parse(readFileSync(`messages/${locale}.json`, 'utf8'));
	delete messages.$schema;
	keys[locale] = new Set(Object.keys(messages));
	for (const [key, value] of Object.entries(messages)) {
		if (texts(value).some((text) => typeof text !== 'string' || text.trim() === '')) {
			console.error(`${locale}.json: "${key}" is empty`);
			problems++;
		}
	}
}

for (const locale of locales) {
	for (const other of locales) {
		for (const key of keys[locale]) {
			if (!keys[other].has(key)) {
				console.error(`"${key}" is in ${locale}.json but missing from ${other}.json`);
				problems++;
			}
		}
	}
}

if (problems > 0) {
	console.error(`\n${problems} problem(s) in the translation files.`);
	process.exit(1);
}
console.log(`Translations OK: ${keys.en.size} messages in ${locales.join(', ')}.`);
