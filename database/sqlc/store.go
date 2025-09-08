package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/virtual_server/logger"
	"go.uber.org/zap"
)

type Store interface {
	Querier
	TraxnProvisionServer(ctx context.Context, transactionproduct TrxnCreateProductParams) (*Server, error)
	ExeTrx(ctx context.Context, fn func(q *Queries) error) error
}

type SQLStore struct {
	*Queries
	db *pgxpool.Pool
}

func NewSQLStore(db *pgxpool.Pool) Store {
	return &SQLStore{
		Queries: New(db),
		db:      db,
	}
}

func (store *SQLStore) ExeTrx(ctx context.Context, fn func(q *Queries) error) error {

	tx, terr := store.db.BeginTx(ctx, pgx.TxOptions{})

	if terr != nil {
		return terr
	}
	qrs := New(tx)
	if qerr := fn(qrs); qerr != nil {
		if rberr := tx.Rollback(ctx); rberr != nil {
			return fmt.Errorf("qery error %v, rollback error %v", qerr, rberr)
		}
		return qerr
	}
	return tx.Commit(ctx)

}

type TrxnCreateProductParams struct {
	Name       string  `json:"name"`
	Region     string  `json:"region"`
	TypeID     int64   `json:"type_id"`
	HourlyRate float64 `json:"hourly_rate"`
	Status     string  `json:"status"`
}

func (s *SQLStore) TraxnProvisionServer(ctx context.Context, transactionproduct TrxnCreateProductParams) (*Server, error) {
	var provisionedServer Server
	err := s.ExeTrx(ctx, func(q *Queries) error {
		var err error
		serverType, err := q.GetServerTypeByID(ctx, int32(transactionproduct.TypeID))
		if err != nil {
			logger.Error("server error", zap.String("error", err.Error()))

			return err
		}
		cServer := CreateServerParams{
			Name:   transactionproduct.Name,
			Region: transactionproduct.Region,
			TypeID: &serverType.ID,
		}
		createdServer, err := q.CreateServer(ctx, cServer)
		if err != nil {
			logger.Error("server error", zap.String("error", err.Error()))
			return err
		}
		str := "server provisioned"
		serverLog := LogServerEventParams{
			ServerID:  createdServer.ID,
			EventType: "provision",
			Details:   &str,
		}
		_, err = q.LogServerEvent(ctx, serverLog)
		if err != nil {
			logger.Error("server error", zap.String("error", err.Error()))

			return err
		}
		provisionedServer = createdServer
		return err
	})
	if err != nil {
		return nil, err
	}
	return &provisionedServer, nil
}
