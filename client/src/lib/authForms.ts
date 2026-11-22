// The login and signup forms' own checks, run before sending so mistakes
// show at once, under the right field, in the app's language. (The
// browser's own bubbles come in its language and style, so the forms use
// `novalidate`.) The server checks the same rules again
// (backend/internal/handlers/validate.go); its error codes are the ones
// used here, so a message reads the same whichever side caught it.

export type LoginField = 'username' | 'password';
// `code` is the shared sign-up code. Only the server knows whether one is
// needed (REGISTRATION_CODE), so the form never checks it itself.
export type SignupField = 'username' | 'email' | 'password' | 'repeatPassword' | 'code';

/** Error codes per field; a field without a problem has no entry. */
export type FieldErrors<F extends string> = Partial<Record<F, string>>;

// Same as the server's usernamePattern.
const USERNAME = /^[A-Za-z0-9_]{3,20}$/;
const MIN_PASSWORD_CHARS = 8;
// bcrypt ignores anything after 72 bytes, so the server refuses more.
const MAX_PASSWORD_BYTES = 72;

export function checkLogin(form: Record<LoginField, string>): FieldErrors<LoginField> {
	const errors: FieldErrors<LoginField> = {};
	if (form.username.trim() === '') errors.username = 'field_required';
	if (form.password === '') errors.password = 'field_required';
	return errors;
}

export function checkSignup(form: Record<SignupField, string>): FieldErrors<SignupField> {
	const errors: FieldErrors<SignupField> = {};
	const username = form.username.trim();
	if (username === '') errors.username = 'field_required';
	else if (!USERNAME.test(username)) errors.username = 'invalid_username';

	const email = form.email.trim();
	if (email === '') errors.email = 'field_required';
	// Deliberately loose, like the server: it only catches obvious typos.
	else if (!/^[^\s@]+@[^\s@]+\.[^\s@.]+$/.test(email)) errors.email = 'invalid_email';

	// The password is used exactly as typed (spaces count), and its length
	// is counted in characters, like the server does.
	if (form.password === '') errors.password = 'field_required';
	else if ([...form.password].length < MIN_PASSWORD_CHARS) errors.password = 'password_too_short';
	else if (new TextEncoder().encode(form.password).length > MAX_PASSWORD_BYTES)
		errors.password = 'password_too_long';

	if (form.repeatPassword === '') errors.repeatPassword = 'field_required';
	else if (form.repeatPassword !== form.password) errors.repeatPassword = 'passwords_dont_match';
	return errors;
}

/** Which signup field a server error code is about, so it shows under that field. */
export function signupErrorField(code: string): SignupField | null {
	switch (code) {
		case 'invalid_username':
		case 'username_taken':
			return 'username';
		case 'invalid_email':
		case 'email_taken':
			return 'email';
		case 'password_too_short':
		case 'password_too_long':
			return 'password';
		case 'registration_code_invalid':
			return 'code';
		default:
			return null;
	}
}
