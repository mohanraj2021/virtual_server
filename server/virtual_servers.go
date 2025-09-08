package server

import (
	"context"
	"net/http"
	"net/netip"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	models "github.com/virtual_server/custom_model"
	database "github.com/virtual_server/database/sqlc"
	"github.com/virtual_server/fsm"
	"github.com/virtual_server/helpers"
	"go.uber.org/zap"
)

func (serv *Server) startServers(c *gin.Context) {
	ticker := time.NewTicker(10 * time.Minute)
	go func() {
		for range ticker.C {

			servers, sErr := serv.Store.ListActiveServers(c)
			if sErr != nil {
				serv.Logger.Error("server error", zap.String("error", sErr.Error()))
				c.JSON(http.StatusInternalServerError, gin.H{
					"message": "server error",
				})
				return
			}

			for _, server := range servers {
				serv := &models.VirtualServer{
					ID:                 server.ID,
					Name:               server.Name,
					Region:             server.Region,
					Status:             server.Status,
					CreatedAt:          server.CreatedAt.Time,
					UpdatedAt:          server.UpdatedAt.Time,
					StartTime:          server.StartTime.Time,
					TotalActiveSeconds: server.TotalActiveSeconds,
					IP:                 server.Ip,
				}
				models.VirtualServersMap[server.ID] = serv

			}
		}
	}()
	go simulateServers(&models.VirtualServersMap)
	go updateServersDetailsInDatabase(serv, &models.VirtualServersMap)
	c.JSON(http.StatusOK, gin.H{
		"message": "success,Servers are simulated",
	})

}

func simulateServers(servers *map[pgtype.UUID]*models.VirtualServer) {
	ticker := time.NewTicker(10 * time.Second)
	for range ticker.C {
		for _, server := range *servers {
			server.Mu.Lock()
			timeNow := time.Now()
			serverActiveSecond := server.TotalActiveSeconds
			startTime := server.StartTime.Unix()
			elopsedTime := timeNow.Unix() - startTime
			server.TotalActiveSeconds = serverActiveSecond + elopsedTime
			server.Mu.Unlock()
		}
	}
}

func updateServersDetailsInDatabase(serv *Server, servers *map[pgtype.UUID]*models.VirtualServer) {
	ticker := time.NewTicker(20 * time.Second)
	for range ticker.C {
		updates := database.BulkUpdateServersParams{
			Column1: make([]pgtype.UUID, len(*servers)),
			Column2: make([]string, len(*servers)),
			Column3: make([]string, len(*servers)),
			Column4: make([]int32, len(*servers)),
			Column5: make([]string, len(*servers)),
			Column6: make([]pgtype.Timestamptz, len(*servers)),
			Column7: make([]int64, len(*servers)),
			Column8: make([]netip.Addr, len(*servers)),
		}
		for _, server := range *servers {
			server.Mu.Lock()
			updates.Column1 = append(updates.Column1, server.ID)
			updates.Column2 = append(updates.Column2, server.Name)
			updates.Column3 = append(updates.Column3, server.Region)
			updates.Column4 = append(updates.Column4, int32(server.TypeID))
			updates.Column5 = append(updates.Column5, server.Status)
			updates.Column6 = append(updates.Column6, helpers.ToTimestamptz(server.StartTime))
			updates.Column7 = append(updates.Column7, server.TotalActiveSeconds)
			server.Mu.Unlock()
		}

		serv.Store.BulkUpdateServers(context.Background(), updates)
	}
}

func (server *Server) provisionServer(c *gin.Context) {

	type reqServer struct {
		Name       string  `json:"name"`
		Region     string  `json:"region"`
		TypeID     int64   `json:"type_id"`
		HourlyRate float64 `json:"hourly_rate"`
		Status     string  `json:"status"`
	}
	var serverReq reqServer
	if err := c.ShouldBindJSON(&serverReq); err != nil {
		server.Logger.Error("server error", zap.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "server error",
		})
		return
	}

	provionServerTransactioPrams := database.TrxnCreateProductParams{
		Name:       serverReq.Name,
		Region:     serverReq.Region,
		TypeID:     serverReq.TypeID,
		HourlyRate: serverReq.HourlyRate,
		Status:     serverReq.Status,
	}

	_, pErr := server.Store.TraxnProvisionServer(c.Request.Context(), provionServerTransactioPrams)
	if pErr != nil {
		server.Logger.Error("server error", zap.String("error", pErr.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "not able to provision server",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "server provisioned",
	})
}

func (serv *Server) getServer(c *gin.Context) {
	serverId, pErr := uuid.Parse(c.Param("id"))
	if pErr != nil {
		serv.Logger.Error("server error", zap.String("error", pErr.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "server error",
		})
		return
	}
	pid := pgtype.UUID{
		Bytes: serverId, // parsed is [16]byte
		Valid: true,
	}
	server, sErr := serv.Store.GetServerWithCost(c.Request.Context(), pid)
	if sErr != nil {
		serv.Logger.Error("server error", zap.String("error", sErr.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "server error",
			"error":   sErr.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"server": server,
	})
}

func (serv *Server) updateServerState(c *gin.Context) {
	uuid, pErr := uuid.Parse(c.Param("id"))
	if pErr != nil {
		serv.Logger.Error("server error", zap.String("error", pErr.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "server error",
		})
		return
	}
	pid := pgtype.UUID{
		Bytes: uuid, // parsed is [16]byte
		Valid: true,
	}
	type reqServer struct {
		Action string `json:"action"`
	}
	var req reqServer
	if err := c.ShouldBindJSON(&req); err != nil {
		serv.Logger.Error("server error", zap.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "server error",
		})
		return
	}
	server, sErr := serv.Store.GetServerByID(c.Request.Context(), pid)
	if sErr != nil {
		serv.Logger.Error("server error", zap.String("error", sErr.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "server error",
		})
		return
	}
	if !fsm.IsValidTransition(server.Status, req.Action) {
		serv.Logger.Error("server error", zap.String("error", "invalid state transition"))
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "server error",
		})
		return
	}
	nextState, nErr := fsm.GetNextState(server.Status, req.Action)
	if nErr != nil {
		serv.Logger.Error("server error", zap.String("error", nErr.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "server error",
		})
		return
	}
	uErr := serv.Store.UpdateServerState(c.Request.Context(), database.UpdateServerStateParams{
		Column1: server.ID,
		Status:  nextState,
	})
	if uErr != nil {
		serv.Logger.Error("server error", zap.String("error", uErr.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "server error",
		})
		return
	}
	_, lErr := serv.Store.LogServerEvent(c.Request.Context(), database.LogServerEventParams{
		ServerID:  server.ID,
		EventType: req.Action,
		Details:   &nextState,
	})
	if lErr != nil {
		serv.Logger.Error("server error", zap.String("error", lErr.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "server error",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "server state updated",
	})

}

func (server *Server) listAllServers(c *gin.Context) {
	type reqServer struct {
		Region string `json:"region" binding:"omitempty,region"`
		Status string `json:"status" binding:"omitempty,oneof=pending running stopped terminated"`
		Types  string `json:"types" binding:"omitempty,type"`
		Limit  int32  `json:"limit" binding:"numeric"`
		Offset int32  `json:"offset" binding:"numeric"`
	}
	var req reqServer
	if err := c.ShouldBindJSON(&req); err != nil {
		server.Logger.Error("server error", zap.String("error", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "server error",
		})
		return
	}
	param := database.ListServersParams{
		Column1: req.Region,
		Column2: req.Status,
		Column3: req.Types,
		Limit:   req.Limit,
		Offset:  req.Offset,
	}

	servers, sErr := server.Store.ListServers(c.Request.Context(), param)
	if sErr != nil {
		server.Logger.Error("server error", zap.String("error", sErr.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "server error",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"servers": servers,
	})

}

func (server *Server) getServerLogs(c *gin.Context) {
	serverId, pErr := uuid.Parse(c.Param("id"))
	if pErr != nil || len(serverId) == 36 {
		server.Logger.Error("server error", zap.String("error", pErr.Error()))
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid server id",
		})
		return
	}
	pid := pgtype.UUID{
		Bytes: serverId, // parsed is [16]byte
		Valid: true,
	}
	logs, lErr := server.Store.ListServerLogs(c.Request.Context(), pid)
	if lErr != nil {
		server.Logger.Error("server error", zap.String("error", lErr.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "server error",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"logs": logs,
	})
}
