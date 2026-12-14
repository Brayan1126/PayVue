import {
  parseLocalDate,
  monthlySummary,
  daysUntilPayment,
  remainingInstallments,
  paymentsByMonth,
} from './finance';

// Fecha fija para que las pruebas no dependan del día en que se ejecutan.
const NOV_7_2026 = new Date(2026, 10, 7);

describe('UT-F01 parseLocalDate', () => {
  test('interpreta AAAA-MM-DD como fecha local (sin desfase de zona horaria)', () => {
    const d = parseLocalDate('2026-11-01');
    expect([d.getFullYear(), d.getMonth(), d.getDate()]).toEqual([2026, 10, 1]);
  });

  test('devuelve null con valores inválidos', () => {
    expect(parseLocalDate('')).toBeNull();
    expect(parseLocalDate(undefined)).toBeNull();
  });
});

describe('UT-F02 monthlySummary', () => {
  test('suma solo ingresos del mes actual y cuotas de deudas pendientes', () => {
    const incomes = [
      { amount: 3500000, date: '2026-11-01' },
      { amount: 280000, date: '2026-11-05' },
      { amount: 999999, date: '2026-10-30' }, // otro mes: no cuenta
    ];
    const debts = [
      { installment_amount: 200000, paid: false },
      { installment_amount: 250000, paid: false },
      { installment_amount: 100000, paid: true }, // pagada: no cuenta
    ];
    expect(monthlySummary(incomes, debts, NOV_7_2026)).toEqual({
      monthlyIncome: 3780000,
      monthlyInstallments: 450000,
      savings: 3330000,
    });
  });

  test('el ahorro puede ser negativo', () => {
    const { savings } = monthlySummary([], [{ installment_amount: 100, paid: false }], NOV_7_2026);
    expect(savings).toBe(-100);
  });
});

describe('UT-F03 daysUntilPayment', () => {
  test('día de pago más adelante en el mes', () => {
    expect(daysUntilPayment(15, NOV_7_2026)).toBe(8);
  });

  test('el día de pago es hoy', () => {
    expect(daysUntilPayment(7, NOV_7_2026)).toBe(0);
  });

  test('si ya pasó, cuenta hasta el mes siguiente', () => {
    expect(daysUntilPayment(5, NOV_7_2026)).toBe(28); // 5 de diciembre
  });

  test('día 31 en un mes de 30 días usa el último día del mes', () => {
    expect(daysUntilPayment(31, NOV_7_2026)).toBe(23); // 30 de noviembre
  });
});

describe('UT-F04 remainingInstallments', () => {
  test('redondea hacia arriba la cuota parcial', () => {
    expect(remainingInstallments({ remaining_amount: 1100, installment_amount: 200 })).toBe(6);
    expect(remainingInstallments({ remaining_amount: 0, installment_amount: 200 })).toBe(0);
    expect(remainingInstallments({ remaining_amount: 500, installment_amount: 0 })).toBe(0);
  });
});

describe('UT-F05 paymentsByMonth', () => {
  test('agrupa los pagos del año por mes', () => {
    const totals = paymentsByMonth(
      [
        { amount: 200000, date: '2026-11-03' },
        { amount: 100000, date: '2026-11-20' },
        { amount: 50000, date: '2026-01-15' },
        { amount: 70000, date: '2025-11-03' }, // otro año
      ],
      2026
    );
    expect(totals[10]).toBe(300000);
    expect(totals[0]).toBe(50000);
    expect(totals.reduce((a, b) => a + b, 0)).toBe(350000);
  });
});
