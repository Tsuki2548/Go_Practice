package repository

import (
	"bank/errs"
	"errors"

	"gorm.io/gorm"
)

type accountRepositoryDB struct {
	db *gorm.DB
}

func NewAccountRepositoryDB(db *gorm.DB) *accountRepositoryDB {
	return &accountRepositoryDB{db: db}
}

func (repo *accountRepositoryDB) CreateAccount(account Account) (*Account, error) {
	row := Account{Owner: account.Owner, Balance: account.Balance}
	err := repo.db.Create(&row).Error
	if err != nil {
		return nil, err //database error
	}
	return &row, nil
}

func (repo *accountRepositoryDB) GetAccountByID(id int) (*Account, error) {
	row := Account{}
	err := repo.db.First(&row, "account_id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errs.ErrAccountNotFound //cannot found
	}

	if err != nil {
		return nil, err //database error
	}

	return &row, nil
}

func (repo *accountRepositoryDB) Deposit(accountID int, amount float64) (*Account, error) {
	row := Account{}
	err := repo.db.Transaction(func(tx *gorm.DB) error {
		err := tx.First(&row, "account_id = ?", accountID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errs.ErrAccountNotFound //cannot found
		}

		if err != nil {
			return err //database error
		}

		result := tx.Model(&Account{}).Where("account_id = ?", accountID).UpdateColumn("balance", gorm.Expr("balance + ?", amount))
		if result.Error != nil {
			return result.Error //database error
		}
		err = tx.First(&row, "account_id = ?", accountID).Error //คืนข้อมูลหลังจาก update ให้ row
		if err != nil {
			return err //database error
		}
		return nil //pass
	})

	if err != nil {
		return nil, err //error from transaction
	}
	return &row, nil
}

func (repo *accountRepositoryDB) Withdraw(accountID int, amount float64) (*Account, error) {
	row := Account{}
	err := repo.db.Transaction(func(tx *gorm.DB) error {
		err := tx.First(&row, "account_id = ?", accountID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errs.ErrAccountNotFound //cannot found
		}

		if err != nil {
			return err //database error
		}

		result := tx.Model(&Account{}).Where("account_id = ? AND balance >= ?", accountID, amount).UpdateColumn("balance", gorm.Expr("balance - ?", amount))
		if result.Error != nil {
			return result.Error //database error
		}
		if result.RowsAffected == 0 {
			return errs.ErrInsufficientFunds //not enough balance
		}

		err = tx.First(&row, "account_id = ?", accountID).Error //คืนข้อมูลหลังจาก update ให้ row
		if err != nil {
			return err //database error
		}
		return nil //pass
	})

	if err != nil {
		return nil, err //error from transaction
	}
	return &row, nil
}
