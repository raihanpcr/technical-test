package main

import (
	"log"
	"os"
	"technical-test/internal/application"
	"technical-test/internal/domain/admins"
	"technical-test/internal/domain/goals"
	"technical-test/internal/domain/match_reports"
	"technical-test/internal/domain/matchs"
	"technical-test/internal/domain/players"
	"technical-test/internal/domain/teams"
	"technical-test/internal/infrastructure/configs"
	"technical-test/internal/infrastructure/repository"
	handler "technical-test/internal/interfaces/http"
	"technical-test/internal/interfaces/routes"
	"technical-test/pkg/hasher"
	"technical-test/pkg/jwt"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	godotenv.Load()

	db := configs.DBInit()

	if err := db.AutoMigrate(
		&teams.Team{},
		&players.Player{},
		&matchs.Match{},
		&goals.Goal{},
		&match_reports.MatchReport{},
		&admins.Admin{},
	); err != nil{
		panic("Auto migrate fail : " + err.Error())
	}

	log.Println("Database migrated successfully ✅")

	jwtSecret := os.Getenv("JWT_SECRET")

	adminRepo := repository.NewUserRepository(db)
	passwordHasher := hasher.NewBcrypt()
	jwtManager := jwt.NewManager(jwtSecret)
	authService := application.NewAuthService(adminRepo, passwordHasher, jwtManager)
	adminHandler := handler.NewAuthHandler(authService)

	teamRepo := repository.NewTeamRepository(db)
	teamService := application.NewTeamService(teamRepo)
	teamHandler := handler.NewTeamHandler(teamService)

	playerRepo := repository.NewPlayerRepository(db)
	playerService := application.NewPlayerService(playerRepo)
	playerHandler := handler.NewPlayerHandler(playerService)

	matchRepo := repository.NewMatchRepository(db)
	matchService := application.NewMatchService(matchRepo, teamRepo)
	matchHandler := handler.NewMatchHandler(matchService)

	goalRepo := repository.NewGoalRepository(db)
	goalService := application.NewGoalService(goalRepo)
	goalHandler := handler.NewGoalHandler(goalService)

	reportService := application.NewReportService(matchRepo, teamRepo)
	reportHandler := handler.NewReportHandler(reportService)
	// === Setup Gin ===
	r := gin.Default()
	api := r.Group("/api/v1")

	// Register all route groups here
	routes.RegisterAdminRoutes(api, adminHandler)
	routes.RegisterTeamRoutes(api, teamHandler, jwtManager)
	routes.RegisterPlayerRoutes(api, playerHandler, jwtManager)
	routes.RegisterMatchRoutes(api, matchHandler, jwtManager)
	routes.RegisterGoalRoutes(api, goalHandler, jwtManager)
	routes.RegisterReportRoutes(api, reportHandler)

	// === Start Server ===
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running at http://localhost:%s", port)
	r.Run(":" + port)

}