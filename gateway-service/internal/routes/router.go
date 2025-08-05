package routes

import (
	"github.com/go-chi/chi/v5"
	services2 "github.com/iamdmitryvolkov0/microservices/gateway-service/internal/services"
)

func InitRoutes(s *services2.GatewayService) *chi.Mux {
	r := chi.NewRouter()

	r.Post("/create", services2.HandleCreateTask(s))
	r.Get("/list", services2.HandleListTasks(s))
	r.Delete("/delete", services2.HandleDeleteTask(s))
	r.Put("/done", services2.HandleDoneTask(s))

	return r
}
