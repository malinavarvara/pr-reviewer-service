package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	db "pr-reviewer-service/db/sqlc"
	"pr-reviewer-service/handlers"
	"pr-reviewer-service/services"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

func main() {
	conn, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("cannot connect to db:", err)
	}

	queries := db.New(conn)
	store := db.NewStore(conn)
	prService := services.NewPullRequestService(store)

	userHandler := handlers.NewUserHandler(queries)
	teamHandler := handlers.NewTeamHandler(queries, conn)
	prHandler := handlers.NewPullRequestHandler(queries, prService)

	r := mux.NewRouter()

	r.HandleFunc("/health", handlers.HealthCheck).Methods("GET")

	// Users
	r.HandleFunc("/users/{id}", userHandler.GetUserByExternalID).Methods("GET")
	r.HandleFunc("/users", userHandler.ListUsers).Methods("GET")
	r.HandleFunc("/users", userHandler.CreateUser).Methods("POST")
	r.HandleFunc("/users/{id}/active", userHandler.SetUserActive).Methods("PATCH")
	r.HandleFunc("/users/{id}/team", userHandler.UpdateUserTeam).Methods("PATCH")
	r.HandleFunc("/users/{id}", userHandler.UpdateUser).Methods("PUT")
	r.HandleFunc("/users/{id}", userHandler.DeleteUser).Methods("DELETE")

	// Teams
	r.HandleFunc("/teams", teamHandler.ListTeams).Methods("GET")
	r.HandleFunc("/teams/{id}", teamHandler.GetTeam).Methods("GET")
	r.HandleFunc("/teams", teamHandler.AddTeam).Methods("POST")
	r.HandleFunc("/teams/{id}", teamHandler.UpdateTeam).Methods("PUT")
	r.HandleFunc("/teams/{id}", teamHandler.DeleteTeam).Methods("DELETE")
	r.HandleFunc("/teams/{id}/users", teamHandler.ListAllTeamUsers).Methods("GET")
	r.HandleFunc("/teams/{id}/users/active", teamHandler.ListActiveTeamUsers).Methods("GET")

	// Pull Requests
	r.HandleFunc("/pull-requests", prHandler.CreatePullRequest).Methods("POST")
	r.HandleFunc("/pull-requests/{id}", prHandler.GetPullRequest).Methods("GET")
	r.HandleFunc("/pull-requests", prHandler.ListPullRequests).Methods("GET")
	r.HandleFunc("/pull-requests/{id}/status", prHandler.UpdatePullRequestStatus).Methods("PATCH")
	r.HandleFunc("/pull-requests/{id}", prHandler.DeletePullRequest).Methods("DELETE")

	r.HandleFunc("/pull-requests/{id}/reviewers", prHandler.AssignReviewer).Methods("POST")
	r.HandleFunc("/pull-requests/{id}/reviewers", prHandler.GetReviewersByPullRequest).Methods("GET")
	r.HandleFunc("/users/{id}/assigned-pull-requests", userHandler.GetAssignedPullRequests).Methods("GET")
	r.HandleFunc("/pull-requests/{pr_id}/reviewers/{reviewer_id}", prHandler.ReassignReviewer).Methods("PATCH")
	r.HandleFunc("/pull-requests/{pr_id}/reviewers/{reviewer_id}", prHandler.RemoveReviewer).Methods("DELETE")

	port := ":8080"
	log.Printf("Server listening on port %s", port)
	log.Fatal(http.ListenAndServe(port, r))
}
