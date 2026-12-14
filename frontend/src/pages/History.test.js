import React from 'react';
import { render, screen, within } from '@testing-library/react';
import { MemoryRouter, Routes, Route } from 'react-router-dom';
import History, { resolveHistoryTab } from './History';
import Dashboard from './Dashboard';
import { api } from '../config/api';

jest.mock('../config/api', () => ({
  __esModule: true,
  default: 'http://localhost:8080',
  api: { get: jest.fn(), put: jest.fn(), delete: jest.fn() },
  receiptUrl: (p) => p,
  clearUserData: jest.fn(),
}));

const DATA = {
  '/finances/income': [{ id: 1, amount: 3500000, source: 'Salario', date: '2026-11-01' }],
  '/finances/debt': [
    { id: 1, name: 'Tarjeta de crédito', total_amount: 2400000, remaining_amount: 1600000, installment_amount: 200000, payment_day: 15, paid: false },
  ],
  '/finances/payment': [],
};

beforeEach(() => {
  api.get.mockImplementation((url) => Promise.resolve({ data: DATA[url] }));
});

const renderAt = (url) =>
  render(
    <MemoryRouter initialEntries={[url]}>
      <Routes>
        <Route path="/dashboard" element={<Dashboard />} />
        <Route path="/history" element={<History />} />
      </Routes>
    </MemoryRouter>
  );

describe('UT-F08 resolveHistoryTab', () => {
  test('por defecto abre Ingresos y acepta solo pestañas conocidas', () => {
    expect(resolveHistoryTab(null)).toBe('incomes');
    expect(resolveHistoryTab('hack')).toBe('incomes');
    expect(resolveHistoryTab('payments')).toBe('payments');
  });
});

describe('IT-F01 refinamiento de navegación al historial (hallazgo de la prueba en Maze)', () => {
  test('el Dashboard tiene un enlace directo al historial de ingresos', async () => {
    renderAt('/dashboard');
    const link = await screen.findByRole('link', { name: /ver historial de ingresos/i });
    expect(link).toHaveAttribute('href', '/history?tab=incomes');
  });

  test('/history abre directamente en la pestaña Ingresos', async () => {
    renderAt('/history');
    const tab = await screen.findByRole('tab', { name: /ingresos \(1\)/i });
    expect(tab).toHaveAttribute('aria-selected', 'true');
    expect(await screen.findByText('Salario')).toBeInTheDocument();
  });

  test('?tab=debts abre la pestaña Deudas', async () => {
    renderAt('/history?tab=debts');
    const tab = await screen.findByRole('tab', { name: /deudas \(1\)/i });
    expect(tab).toHaveAttribute('aria-selected', 'true');
    const tablist = tab.parentElement;
    expect(within(tablist).getByRole('tab', { name: /ingresos/i })).toHaveAttribute('aria-selected', 'false');
  });
});
