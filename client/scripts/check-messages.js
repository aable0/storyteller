// Checks that messages/en.json and messages/tr.json have exactly the
// same keys and no empty texts. Run by `npm run lint`.
//
// Paraglide quietly falls back to English when a Turkish text is missing,
// so without this check a forgotten translation would only be noticed
// by someone reading the Turkish interface.

import { readFileSync } from 'node:fs';

const locales = ['en', 'tr'];
const keys = {};
let problems = 0;

for (const locale of locales) {
	const messages = JSON.parse(readFileSync(`messages/${locale}.json`, 'utf8'));
	delete messages.$schema;
	keys[locale] = new Set(Object.keys(messages));
	for (const [key, text] of Object.entries(messages)) {
		if (typeof text !== 'string' || text.trim() === '') {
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
