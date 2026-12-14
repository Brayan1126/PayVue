package payment

import (
	"context"
	"database/sql"
	"errors"

	"github.com/payvue/payvue-backend/pkg/domain/payment"
)

type repository struct {
	db *sql.DB
}

// NewRepository crea el repositorio SQLite de pagos.
func NewRepository(db *sql.DB) payment.Repository {
	return &repository{db: db}
}

// CreatePayment inserta el pago y descuenta el monto de la deuda en una sola
// transacción: si algo falla, no queda ni el pago ni el descuento.
func (r *repository) CreatePayment(ctx context.Context, p *payment.Payment) (*payment.Payment, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, payment.ErrDatabaseError
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
		INSERT INTO payments (user_id, amount, debt_id, receipt_filename, date, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		p.UserID, p.Amount, p.DebtID, p.ReceiptFilename, p.Date, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		return nil, payment.ErrDatabaseError
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, payment.ErrDatabaseError
	}
	p.ID = int(id)

	// El saldo nunca baja de 0; al llegar a 0 la deuda queda marcada como pagada.
	_, err = tx.ExecContext(ctx, `
		UPDATE debts
		SET remaining_amount = MAX(remaining_amount - ?, 0),
		    paid = CASE WHEN remaining_amount - ? <= 0 THEN 1 ELSE paid END,
		    updated_at = ?
		WHERE id = ?`,
		p.Amount, p.Amount, p.UpdatedAt, p.DebtID,
	)
	if err != nil {
		return nil, payment.ErrDatabaseError
	}

	if err := tx.Commit(); err != nil {
		return nil, payment.ErrDatabaseError
	}
	return p, nil
}

func (r *repository) GetPaymentsByUserID(ctx context.Context, userID int) ([]payment.PaymentWithDebt, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT p.id, p.user_id, p.amount, p.debt_id, COALESCE(p.receipt_filename, ''), p.date, p.created_at, p.updated_at,
		       d.name, d.remaining_amount, d.installment_amount
		FROM payments p
		JOIN debts d ON p.debt_id = d.id
		WHERE p.user_id = ?
		ORDER BY p.date DESC, p.id DESC`, userID)
	if err != nil {
		return nil, payment.ErrDatabaseError
	}
	defer rows.Close()

	payments := []payment.PaymentWithDebt{}
	for rows.Next() {
		var pwd payment.PaymentWithDebt
		if err := rows.Scan(
			&pwd.ID, &pwd.UserID, &pwd.Amount, &pwd.DebtID, &pwd.ReceiptFilename, &pwd.Date, &pwd.CreatedAt, &pwd.UpdatedAt,
			&pwd.DebtName, &pwd.DebtRemainingAmount, &pwd.DebtInstallmentAmount,
		); err != nil {
			return nil, payment.ErrDatabaseError
		}
		payments = append(payments, pwd)
	}
	if err := rows.Err(); err != nil {
		return nil, payment.ErrDatabaseError
	}
	return payments, nil
}

func (r *repository) GetPaymentByID(ctx context.Context, id int) (*payment.Payment, error) {
	return r.getOne(ctx, `WHERE id = ?`, id)
}

func (r *repository) GetPaymentByReceipt(ctx context.Context, filename string) (*payment.Payment, error) {
	return r.getOne(ctx, `WHERE receipt_filename = ?`, filename)
}

func (r *repository) getOne(ctx context.Context, where string, arg interface{}) (*payment.Payment, error) {
	var p payment.Payment
	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, amount, debt_id, COALESCE(receipt_filename, ''), date, created_at, updated_at
		FROM payments `+where, arg).Scan(
		&p.ID, &p.UserID, &p.Amount, &p.DebtID, &p.ReceiptFilename, &p.Date, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, payment.ErrPaymentNotFound
		}
		return nil, payment.ErrDatabaseError
	}
	return &p, nil
}

// DeletePayment borra el pago y devuelve su monto a la deuda (sin superar el
// total) en una sola transacción.
func (r *repository) DeletePayment(ctx context.Context, p *payment.Payment) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return payment.ErrDatabaseError
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `DELETE FROM payments WHERE id = ?`, p.ID)
	if err != nil {
		return payment.ErrDatabaseError
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return payment.ErrPaymentNotFound
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE debts
		SET remaining_amount = MIN(remaining_amount + ?, total_amount),
		    paid = CASE WHEN MIN(remaining_amount + ?, total_amount) > 0 THEN 0 ELSE paid END
		WHERE id = ?`,
		p.Amount, p.Amount, p.DebtID,
	)
	if err != nil {
		return payment.ErrDatabaseError
	}

	if err := tx.Commit(); err != nil {
		return payment.ErrDatabaseError
	}
	return nil
}
