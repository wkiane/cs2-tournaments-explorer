// Package database abre as conexões com Postgres e Redis.
package database

import (
	"context"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ConnectPostgres abre o pool GORM sem pingar: a API sobe mesmo com o banco
// fora do ar e o /api/health reporta database "down". Só falha se a URL for inválida.
func ConnectPostgres(url string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{
		DisableAutomaticPing: true,
		Logger:               logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		// Não propaga o erro do driver: ele pode conter a URL com senha.
		return nil, fmt.Errorf("database: configuração do postgres inválida")
	}
	return db, nil
}

// ClosePostgres fecha o pool de conexões por baixo do GORM.
func ClosePostgres(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// PostgresPinger checa se o Postgres responde.
type PostgresPinger struct {
	DB *gorm.DB
}

func (p PostgresPinger) Ping(ctx context.Context) error {
	sqlDB, err := p.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}
