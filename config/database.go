package config

import (
	"go-rest-api/models"
	"log"

	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func InitDatabase() *gorm.DB {

	dbUser := viper.GetString("database.user")
	dbPass := viper.GetString("database.pass")
	dbHost := viper.GetString("database.host")
	dbPort := viper.GetString("database.port")
	dbName := viper.GetString("database.dbname")

	dsn := dbUser + ":" + dbPass + "@tcp(" + dbHost + ":" + dbPort + ")/" + dbName + "?parseTime=true"

	// koneksi ke database
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalln("Gagal mengkoneksikan ke database", err)
		return nil
	}

	sqldb, _ := db.DB()

	if err := sqldb.Ping(); err != nil {
		log.Fatalln("Gagal ping ke database", err)
		return nil
	}

	if err := db.AutoMigrate(&models.User{}, &models.Profile{}, &models.Post{}, &models.Hobby{}); err != nil {
		log.Fatalln("Gagal membuat tabel user", err)
		return nil
	}

	log.Println("Koneksi ke database berhasil")
	return db
}
