import React from 'react';
import { render, screen } from '@testing-library/react';
import App from './App';
import { setUserData, clearUserData } from './config/api';

beforeEach(() => {
  clearUserData();
  window.history.pushState({}, '', '/');
});

describe('IT-F02 rutas protegidas', () => {
  test('sin sesión, entrar a /dashboard redirige al login', () => {
    window.history.pushState({}, '', '/dashboard');
    render(<App />);
    expect(screen.getByRole('heading', { name: /iniciar sesión/i })).toBeInTheDocument();
  });

  test('una sesión sin token (formato anterior con solo user_id) no da acceso', () => {
    setUserData({ user_id: 1, email: 'ana@mail.com' });
    window.history.pushState({}, '', '/history');
    render(<App />);
    expect(screen.getByRole('heading', { name: /iniciar sesión/i })).toBeInTheDocument();
  });
});
