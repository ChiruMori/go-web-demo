package db

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
)

var db *gorm.DB

func init() {
	//open a db connection
	var err error
	db, err = gorm.Open("mysql", "root:123456@tcp(172.17.0.2:3306)/station?charset=utf8mb4&parseTime=True&loc=Local")
	if err != nil {
		panic("failed to connect database" + err.Error())
	}
	//Migrate the schema
	// db.AutoMigrate(&SoilModel{}, &WeatherData{})
}

func GetWeather(c *gin.Context) {
	var weatherData []WeatherData
	days := c.Param("days")
	err := db.Table("view_weather_by_day").Select("*").
		Where("d >= NOW() - INTERVAL ? DAY", days).
		Scan(&weatherData).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, weatherData)
}

func GetSoil(c *gin.Context) {
	var soilData []SoilModel
	days := c.Param("days")
	err := db.Table("view_soil_by_day").Select("*").
		Where("d >= NOW() - INTERVAL ? DAY", days).
		Scan(&soilData).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, soilData)
}
