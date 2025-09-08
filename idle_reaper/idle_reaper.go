package idlereaper

import (
	"context"
	"time"

	database "github.com/virtual_server/database/sqlc"
	"github.com/virtual_server/logger"
	"go.uber.org/zap"
)

type Reaper struct {
	Db database.Store
}

func New(db database.Store) *Reaper {
	return &Reaper{
		Db: db,
	}
}
func (reaper *Reaper) Reap(ctx context.Context) {

	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		for range ticker.C {
			select {
			case <-ctx.Done():
				return
			default:
				reaper.ReapServer(ctx)
			}
		}
	}()
}

func (reaper *Reaper) ReapServer(ctx context.Context) {

	err := reaper.Db.ExeTrx(ctx, func(q *database.Queries) error {
		var err error
		servers, err := q.GetStoppedServer30Mins(ctx)
		if err != nil {
			logger.Error("repear erro", zap.String("error", err.Error()))
			return err
		}
		for _, servId := range servers {
			updtServer, err := q.UpdateServerStatus(ctx, database.UpdateServerStatusParams{
				ID:     servId,
				Status: "terminated",
			})
			if err != nil {
				logger.Error("repear erro", zap.String("error", err.Error()))
				return err
			}
			str := "The server has been terminated"
			q.LogServerEvent(ctx, database.LogServerEventParams{
				ServerID:  updtServer.ID,
				EventType: updtServer.Status,
				Details:   &str,
			})
		}

		return err
	})

	if err != nil {
		logger.Error("reaper error", zap.String("reaper error", err.Error()))
	}

}
