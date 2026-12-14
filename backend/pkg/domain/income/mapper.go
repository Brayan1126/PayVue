package income

import "github.com/payvue/payvue-backend/pkg/domain/common"

// ToIncomeResponse convierte la entidad en su representación JSON.
func ToIncomeResponse(income *Income) IncomeResponse {
	return IncomeResponse{
		ID:     income.ID,
		Amount: income.Amount,
		Source: income.Source,
		Date:   income.Date.Format(common.DateLayout),
	}
}
