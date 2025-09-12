package global

import (
	"bookstore/config"
	"bookstore/model"
	"context"
	"fmt"
	"log"

	"github.com/go-redis/redis/v8"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DBclient *gorm.DB
var RedisClient *redis.Client

func InitMysql() {
	mysqlConfig := config.APPConfig.Database

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true",
		mysqlConfig.User, mysqlConfig.Password, mysqlConfig.Host, mysqlConfig.Port, mysqlConfig.Name)

	var err error
	DBclient, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatalln("连接数据库失败", err)
	}
	fmt.Println("数据库连接成功")

	// 自动迁移，确保缺失表自动创建
	if err := DBclient.AutoMigrate(
		&model.User{},
		&model.Book{},
		&model.Category{},
		&model.Favorite{},
		&model.Order{},
		&model.OrderItem{},
	); err != nil {
		log.Fatalln("数据库自动迁移失败", err)
	}
}

func InitRedis() {
	redisConfig := config.APPConfig.Redis
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", redisConfig.Host, redisConfig.Port),
		Password: redisConfig.Password,
		DB:       redisConfig.DB,
	})
	RedisClient = client
	str, err := client.Ping(context.TODO()).Result()
	if err != nil {
		log.Fatalln("redis 连接失败")
	}
	fmt.Println("redis 连接成功", str)
}

func GetDB() *gorm.DB {
	return DBclient
}

func CloseDB() {
	if DBclient != nil {
		sqlDB, err := DBclient.DB()
		if err != nil {
			sqlDB.Close()
		}
	}
}
