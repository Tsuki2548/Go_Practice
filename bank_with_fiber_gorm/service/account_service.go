package service

import (
	"bank/errs"
	"bank/repository"
	"strings"
)

type accountService struct {
	accountRepo repository.AccountRepository
}

func NewAccountService(accountRepo repository.AccountRepository) *accountService {
	return &accountService{accountRepo: accountRepo}
}

func (service accountService) CreateAccount(request NewAccountRequest) (*AccountResponse, error) {
	//validation
	ownertrimmed := strings.TrimSpace(request.Owner) //delete space in front and back
	if ownertrimmed == "" {
		return nil, errs.NewBadRequestError("invalid data") //owner is empty
	}
	if request.Balance < 0 {
		return nil, errs.NewBadRequestError("invalid data") //balance is negative
	}

	account := repository.Account{
		Owner:   ownertrimmed,
		Balance: request.Balance,
	}

	newAccount, err := service.accountRepo.CreateAccount(account)
	if err != nil { //error from repository
		return nil, errs.NewUnexpectedError("Unexpected Error") //unexpected error
	}

	accountResponse := AccountResponse{
		ID:      newAccount.ID,
		Owner:   newAccount.Owner,
		Balance: float64(newAccount.Balance),
	}

	return &accountResponse, nil
}

func (service accountService) GetAccountByID(id int) (*AccountResponse, error) {
	account, err := service.accountRepo.GetAccountByID(id)
	if err != nil { //error from repository
		if err == errs.ErrAccountNotFound {
			return nil, errs.NewNotFoundError(errs.ErrAccountNotFound.Error()) //account not found
		}
		return nil, errs.NewUnexpectedError("Unexpected Error") //unexpected error
	}

	accountResponse := AccountResponse{
		ID:      account.ID,
		Owner:   account.Owner,
		Balance: float64(account.Balance),
	}

	return &accountResponse, nil
}

func (service accountService) Deposit(request ChangeBalanceService) (*AccountResponse, error) {
	//validation
	if request.Id != request.AccountID {
		return nil, errs.NewBadRequestError("id not match") //id in path and body are not match
	}
	if request.Amount <= 0 {
		return nil, errs.NewBadRequestError("invalid amount") //amount is negative or zero
	}

	depositedAccount, err := service.accountRepo.Deposit(request.AccountID, request.Amount)
	if err != nil { //error from repository
		if err == errs.ErrAccountNotFound {
			return nil, errs.NewNotFoundError(errs.ErrAccountNotFound.Error()) //account not found
		}
		return nil, errs.NewUnexpectedError("Unexpected Error") //unexpected error
	}

	AccountResponse := AccountResponse{
		ID:      depositedAccount.ID,
		Owner:   depositedAccount.Owner,
		Balance: float64(depositedAccount.Balance),
	}

	return &AccountResponse, nil
}

func (service accountService) Withdraw(request ChangeBalanceService) (*AccountResponse, error) {
	//validation
	if request.Id != request.AccountID {
		return nil, errs.NewBadRequestError("id not match") //id in path and body are not match
	}
	if request.Amount <= 0 {
		return nil, errs.NewBadRequestError("invalid amount") //amount is negative or zero
	}

	withdrawnAccount, err := service.accountRepo.Withdraw(request.AccountID, request.Amount)
	if err != nil { //error from repository
		if err == errs.ErrAccountNotFound {
			return nil, errs.NewNotFoundError(errs.ErrAccountNotFound.Error()) //account not found
		}
		if err == errs.ErrInsufficientFunds {
			return nil, errs.NewConflictError(errs.ErrInsufficientFunds.Error()) //not enough balance
		}
		return nil, errs.NewUnexpectedError("Unexpected Error") //unexpected error
	}

	AccountResponse := AccountResponse{
		ID:      withdrawnAccount.ID,
		Owner:   withdrawnAccount.Owner,
		Balance: float64(withdrawnAccount.Balance),
	}

	return &AccountResponse, nil
}
