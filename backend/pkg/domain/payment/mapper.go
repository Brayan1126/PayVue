package payment

import (
	"math"

	"github.com/payvue/payvue-backend/pkg/domain/common"
)

// ReceiptURLPrefix es la ruta pública desde la que se descargan los recibos.
const ReceiptURLPrefix = "/finances/payment/receipt/"

// ToPaymentResponse convierte un pago con su deuda en la representación JSON.
func ToPaymentResponse(pwd PaymentWithDebt) PaymentResponse {
	remainingInstallments := 0
	if pwd.DebtInstallmentAmount > 0 {
		remainingInstallments = int(math.Ceil(pwd.DebtRemainingAmount / pwd.DebtInstallmentAmount))
	}

	receiptURL := ""
	if pwd.HasReceipt() {
		receiptURL = ReceiptURLPrefix + pwd.ReceiptFilename
	}

	return PaymentResponse{
		ID:                    pwd.ID,
		DebtID:                pwd.DebtID,
		Amount:                pwd.Amount,
		Date:                  pwd.Date.Format(common.DateLayout),
		CreatedAt:             pwd.CreatedAt.Format(common.DateLayout),
		DebtName:              pwd.DebtName,
		RemainingInstallments: remainingInstallments,
		RemainingAmount:       pwd.DebtRemainingAmount,
		ReceiptURL:            receiptURL,
	}
}
