package routes

import (
    "github.com/gorilla/mux"
    "uec_backend/controllers"
)

func RegisterRoutes() *mux.Router {
    router := mux.NewRouter()
    router.HandleFunc("/api/programs", controllers.GetPrograms).Methods("GET")
    router.HandleFunc("/api/admissions", controllers.AddAdmission).Methods("POST")
    router.HandleFunc("/api/contact", controllers.SaveContact).Methods("POST")
    return router
}
