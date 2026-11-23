package repository

type Account struct {
	ID      int     `gorm:"column:account_id;primaryKey;autoIncrement"`
	Owner   string  `gorm:"column:owner"`
	Balance float64 `gorm:"column:balance"`
}

type AccountRepository interface {
	CreateAccount(account Account) (*Account, error)
	GetAccountByID(id int) (*Account, error)
	Deposit(accountID int, amount float64) (*Account, error)
	Withdraw(accountID int, amount float64) (*Account, error)
}
