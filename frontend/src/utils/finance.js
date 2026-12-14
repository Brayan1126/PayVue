// Cálculos financieros del Dashboard. Son funciones puras (sin React ni red)
// para poder probarlas de forma aislada (ver finance.test.js).

const MS_PER_DAY = 1000 * 60 * 60 * 24;

export const MONTH_LABELS = ['Ene', 'Feb', 'Mar', 'Abr', 'May', 'Jun', 'Jul', 'Ago', 'Sep', 'Oct', 'Nov', 'Dic'];

// Convierte 'AAAA-MM-DD' en fecha local (new Date('2026-11-01') la tomaría en UTC
// y en Colombia mostraría el día anterior).
export const parseLocalDate = (value) => {
  const [y, m, d] = String(value || '').slice(0, 10).split('-').map(Number);
  return y && m && d ? new Date(y, m - 1, d) : null;
};

export const sumBy = (items, field) =>
  items.reduce((total, item) => total + (Number(item[field]) || 0), 0);

const isSameMonth = (date, ref) =>
  date && date.getFullYear() === ref.getFullYear() && date.getMonth() === ref.getMonth();

// Resumen del mes actual: ingresos del mes, cuotas de las deudas pendientes y el ahorro resultante.
export const monthlySummary = (incomes, debts, today = new Date()) => {
  const monthlyIncome = sumBy(incomes.filter((i) => isSameMonth(parseLocalDate(i.date), today)), 'amount');
  const monthlyInstallments = sumBy(debts.filter((d) => !d.paid), 'installment_amount');
  return {
    monthlyIncome,
    monthlyInstallments,
    savings: monthlyIncome - monthlyInstallments,
  };
};

// Días hasta el próximo día de pago. Si el mes no tiene ese día (p. ej. 31 en
// noviembre) se usa el último día del mes.
export const daysUntilPayment = (paymentDay, today = new Date()) => {
  const start = new Date(today.getFullYear(), today.getMonth(), today.getDate());
  const dueIn = (year, month) => {
    const lastDay = new Date(year, month + 1, 0).getDate();
    return new Date(year, month, Math.min(paymentDay, lastDay));
  };
  let due = dueIn(start.getFullYear(), start.getMonth());
  if (due < start) {
    due = dueIn(start.getFullYear(), start.getMonth() + 1);
  }
  return Math.round((due - start) / MS_PER_DAY);
};

export const remainingInstallments = (debt) =>
  debt.installment_amount > 0 ? Math.ceil((debt.remaining_amount || 0) / debt.installment_amount) : 0;

// Total abonado en cada mes del año indicado (índice 0 = enero).
export const paymentsByMonth = (payments, year = new Date().getFullYear()) => {
  const totals = new Array(12).fill(0);
  payments.forEach((p) => {
    const date = parseLocalDate(p.date);
    if (date && date.getFullYear() === year) {
      totals[date.getMonth()] += Number(p.amount) || 0;
    }
  });
  return totals;
};
