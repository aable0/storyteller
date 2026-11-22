import { describe, expect, it } from 'vitest';
import { checkLogin, checkSignup, signupErrorField } from './authForms';

const valid = {
	username: 'P3_Alice',
	email: 'alice@example.com',
	password: 'password123',
	repeatPassword: 'password123',
	code: ''
};

describe('checkLogin', () => {
	it('asks for both fields', () => {
		expect(checkLogin({ username: '  ', password: '' })).toEqual({
			username: 'field_required',
			password: 'field_required'
		});
		expect(checkLogin({ username: 'alice', password: 'x' })).toEqual({});
	});
});

describe('checkSignup', () => {
	it('accepts a valid form', () => {
		expect(checkSignup(valid)).toEqual({});
	});

	it('leaves the sign-up code to the server (it may not need one)', () => {
		expect(checkSignup({ ...valid, code: '' }).code).toBeUndefined();
	});

	it('asks for every field', () => {
		expect(
			checkSignup({ username: '', email: '', password: '', repeatPassword: '', code: '' })
		).toEqual({
			username: 'field_required',
			email: 'field_required',
			password: 'field_required',
			repeatPassword: 'field_required'
		});
	});

	it('uses the server rules for usernames (3–20 ASCII letters, digits, _)', () => {
		for (const username of ['ab', 'a'.repeat(21), 'ayşe', 'has space', 'dash-ed']) {
			expect(checkSignup({ ...valid, username }).username).toBe('invalid_username');
		}
		for (const username of ['abc', 'a'.repeat(20), 'P3_Alice', '  bob  ']) {
			expect(checkSignup({ ...valid, username }).username).toBeUndefined();
		}
	});

	it('catches obvious email typos only', () => {
		for (const email of ['alice', 'alice@', 'alice@example', 'alice@example.', 'a b@example.com']) {
			expect(checkSignup({ ...valid, email }).email).toBe('invalid_email');
		}
		expect(checkSignup({ ...valid, email: 'ALICE@Example.co.uk' }).email).toBeUndefined();
	});

	it('counts password length in characters, and limits it to 72 bytes', () => {
		const tooShort = 'çğışöü1';
		expect(checkSignup({ ...valid, password: tooShort, repeatPassword: tooShort }).password).toBe(
			'password_too_short'
		);
		// 8 characters but 15 bytes: long enough.
		const turkish = 'çğışöüİa';
		expect(checkSignup({ ...valid, password: turkish, repeatPassword: turkish }).password).toBe(
			undefined
		);
		// 37 two-byte characters = 74 bytes.
		const long = 'ş'.repeat(37);
		expect(checkSignup({ ...valid, password: long, repeatPassword: long }).password).toBe(
			'password_too_long'
		);
	});

	it('checks that the passwords match', () => {
		expect(checkSignup({ ...valid, repeatPassword: 'password124' }).repeatPassword).toBe(
			'passwords_dont_match'
		);
	});
});

describe('signupErrorField', () => {
	it('puts server errors under the field they are about', () => {
		expect(signupErrorField('username_taken')).toBe('username');
		expect(signupErrorField('email_taken')).toBe('email');
		expect(signupErrorField('password_too_long')).toBe('password');
		expect(signupErrorField('registration_code_invalid')).toBe('code');
		expect(signupErrorField('network_error')).toBeNull();
	});
});
