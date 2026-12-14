package debt

import "github.com/payvue/payvue-backend/pkg/domain/common"

// ToDebtResponse convierte la entidad en su representación JSON.
func ToDebtResponse(debt *Debt) DebtResponse {
	return DebtResponse{
		ID:                debt.ID,
		Name:              debt.Name,
		TotalAmount:       debt.TotalAmount,
		RemainingAmount:   debt.RemainingAmount,
		DueDate:           debt.DueDate.Format(common.DateLayout),
		InterestRate:      debt.InterestRate,
		NumInstallments:   debt.NumInstallments,
		InstallmentAmount: debt.InstallmentAmount,
		PaymentDay:        debt.PaymentDay,
		RemainingPayments: debt.RemainingPayments(),
		Paid:              debt.Paid,
	}
}
