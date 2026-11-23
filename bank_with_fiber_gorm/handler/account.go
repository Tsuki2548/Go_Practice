package handler

import (
	"bank/errs"
	"bank/service"
	"strconv"

	"github.com/gofiber/fiber/v3"
)

type AccountHandler struct {
	accountSrv service.AccountService
}

func NewAccountHandler(accountSrv service.AccountService) *AccountHandler {
	return &AccountHandler{accountSrv: accountSrv}
}

func (handler *AccountHandler) CreateAccount(c fiber.Ctx) error {
	req := service.NewAccountRequest{}
	err := c.Bind().JSON(&req)
	if err != nil {
		return errs.NewBadRequestError("invalid data") //error from binding
	}

	account, err := handler.accountSrv.CreateAccount(req)
	if err != nil {
		return err //error from service
	}

	return c.JSON(account)
}

func (handler *AccountHandler) GetAccountByID(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return errs.NewBadRequestError("invalid id") //invalid id
	}

	account, err := handler.accountSrv.GetAccountByID(id)
	if err != nil {
		return err //error from service
	}

	return c.JSON(account)
}

func (handler *AccountHandler) Deposit(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return errs.NewBadRequestError("invalid id") //invalid id
	}

	req := service.ChangeBalanceService{}
	err = c.Bind().JSON(&req)
	if err != nil {
		return errs.NewBadRequestError("invalid data") //error from binding
	}

	req.Id = id
	account, err := handler.accountSrv.Deposit(req)
	if err != nil {
		return err //error from service
	}

	return c.JSON(account)
}

func (handler *AccountHandler) Withdraw(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil || id <= 0 {
		return errs.NewBadRequestError("invalid id") //invalid id
	}

	req := service.ChangeBalanceService{}
	err = c.Bind().JSON(&req)
	if err != nil {
		return errs.NewBadRequestError("invalid data") //error from binding
	}

	req.Id = id
	account, err := handler.accountSrv.Withdraw(req)
	if err != nil {
		return err //error from service
	}

	return c.JSON(account)
}
