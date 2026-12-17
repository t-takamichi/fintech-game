package db

import (
	"os"
	"time"

	"github/t-takamichi/fintech-game/backend/stock/internal/entity"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewGormDB(dsn string) (*gorm.DB, error) {
	gdb, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(25)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	if err := gdb.AutoMigrate(
		&entity.Stock{},
		&entity.StockPriceHistory{},
		&entity.StockHolding{},
		&entity.StockOrder{},
	); err != nil {
		return nil, err
	}

	if err := SeedDefaultStocks(gdb); err != nil {
		return nil, err
	}

	return gdb, nil
}

func SeedDefaultStocks(gdb *gorm.DB) error {
	var count int64
	if err := gdb.Model(&entity.Stock{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	defaults := []entity.Stock{
		{
			ID:            uuid.New(),
			Code:          "SWEETS",
			Name:          "わくわくお菓子カンパニー",
			Category:      "お菓子",
			Description:   "みんな大好きなお菓子やグミを作る大人気メーカー",
			BasePrice:     1000,
			CurrentPrice:  1000,
			PreviousPrice: 1000,
			CityLevel:     1,
		},
		{
			ID:            uuid.New(),
			Code:          "GAME",
			Name:          "ミライゲームスタジオ",
			Category:      "ゲーム",
			Description:   "世界中の子どもたちが熱中するゲームを開発",
			BasePrice:     2500,
			CurrentPrice:  2500,
			PreviousPrice: 2500,
			CityLevel:     1,
		},
		{
			ID:            uuid.New(),
			Code:          "ROCKET",
			Name:          "そらとぶロケット開発",
			Category:      "ロケット",
			Description:   "宇宙旅行を目指す夢のロケットベンチャー",
			BasePrice:     5000,
			CurrentPrice:  5000,
			PreviousPrice: 5000,
			CityLevel:     1,
		},
		{
			ID:            uuid.New(),
			Code:          "ROBOT",
			Name:          "おてつだいロボット社",
			Category:      "ロボット",
			Description:   "おうちや学校で働くAIロボットを製造",
			BasePrice:     3000,
			CurrentPrice:  3000,
			PreviousPrice: 3000,
			CityLevel:     1,
		},
		{
			ID:            uuid.New(),
			Code:          "ICE",
			Name:          "ひんやりアイス工場",
			Category:      "グルメ",
			Description:   "季節のフルーツを使ったアイスが大ヒット中",
			BasePrice:     1500,
			CurrentPrice:  1500,
			PreviousPrice: 1500,
			CityLevel:     1,
		},
	}

	return gdb.Create(&defaults).Error
}

func InitDBFromEnv() (*gorm.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		host := getenvDefault("POSTGRES_HOST", "localhost")
		port := getenvDefault("POSTGRES_PORT", "5432")
		user := getenvDefault("POSTGRES_USER", "bank_user")
		pass := getenvDefault("POSTGRES_PASSWORD", "bank_pass")
		dbname := getenvDefault("POSTGRES_DB", "bank_db")
		dsn = "postgres://" + user + ":" + pass + "@" + host + ":" + port + "/" + dbname + "?sslmode=disable"
	}
	return NewGormDB(dsn)
}

func getenvDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
