package main

import (
	"bank/handler"
	"bank/repository"
	"bank/service"
	"fmt"
	"log"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	initConfig()
	db := initDB()
	//_ = db

	repo := repository.NewAccountRepositoryDB(db)
	srv := service.NewAccountService(repo)
	handler := handler.NewAccountHandler(srv)

	app := newApp(*handler)
	log.Fatal(app.Listen(fmt.Sprintf(":%d", viper.GetInt("app.port"))))

}

func initConfig() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	err := viper.ReadInConfig()
	if err != nil {
		panic(err)
	}
}

func initDB() *gorm.DB {
	dsn := fmt.Sprintf("%v:%v@tcp(%v:%v)/%v",
		viper.GetString("db.username"),
		viper.GetString("db.password"),
		viper.GetString("db.host"),
		viper.GetInt("db.port"),
		viper.GetString("db.database"),
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}
	sqlDB.SetConnMaxLifetime(5 * time.Minute)
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(10)

	return db
}

func newApp(h handler.AccountHandler) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: handler.HandlerError,
	})

	app.Use(logger.New())
	app.Use(recover.New())

	app.Post("/accounts", h.CreateAccount)
	app.Get("/accounts/:id", h.GetAccountByID)
	app.Post("/accounts/:id/deposit", h.Deposit)
	app.Post("/accounts/:id/withdraw", h.Withdraw)

	return app
}
