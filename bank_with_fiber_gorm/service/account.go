package service

type NewAccountRequest struct {
	Owner   string  `json:"owner"`
	Balance float64 `json:"balance"`
}

type ChangeBalanceService struct {
	Id        int     `json:"-"`
	AccountID int     `json:"id"`
	Amount    float64 `json:"amount"`
}

type AccountResponse struct {
	ID      int     `json:"account_id"`
	Owner   string  `json:"owner"`
	Balance float64 `json:"balance"`
}

type AccountService interface {
	CreateAccount(request NewAccountRequest) (*AccountResponse, error)
	GetAccountByID(id int) (*AccountResponse, error)
	Deposit(request ChangeBalanceService) (*AccountResponse, error)
	Withdraw(request ChangeBalanceService) (*AccountResponse, error)
}
