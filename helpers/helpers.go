package helpers

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	models "github.com/virtual_server/custom_model"
	database "github.com/virtual_server/database/sqlc"
)

func ToTimestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func ServersToChunks[T database.Server](slice []models.VirtualServer, n int) [][]models.VirtualServer {
	if n <= 0 {
		return nil
	}

	var chunks [][]models.VirtualServer
	for i := 0; i < len(slice); i += n {
		end := i + n
		if end > len(slice) {
			end = len(slice)
		}
		chunks = append(chunks, slice[i:end])
	}
	return chunks
}
