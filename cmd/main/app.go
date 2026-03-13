// package main

// import (
// 	"cars/internal/config"
// 	handlermanager "cars/internal/handlers/manager"
// 	"cars/pkg/client/postgresql"
// 	"cars/pkg/logging"
// 	repeatable "cars/pkg/utils"
// 	"context"
// 	"fmt"
// 	"net"
// 	"net/http"
// 	"time"

// 	"github.com/gorilla/mux"
// 	"github.com/jackc/pgx/v4/pgxpool"
// 	"github.com/rs/cors"
// )

// func main() {
// 	cfg := config.GetConfig()
// 	logger := logging.GetLogger()
// 	postgresSQLClient, err := postgresql.NewClient(context.TODO(), 3, cfg.Storage)

// 	if err != nil {
// 		logger.Fatalf("%v", err)
// 	}

// 	err = repeatable.CrateDir()

// 	start(handlermanager.Manager(postgresSQLClient, logger), cfg, postgresSQLClient)

// }

// func start(router *mux.Router, cfg *config.Config, pGPool *pgxpool.Pool) {
// 	logger := logging.GetLogger()
// 	logger.Info("start application")

// 	var listener net.Listener
// 	var listenErr error

// 	logger.Info("listen tcp")
// 	listener, listenErr = net.Listen("tcp", fmt.Sprintf("%s:%s", cfg.Listen.BindIP, cfg.Listen.Port))
// 	logger.Infof("server is listening port %s:%s", cfg.Listen.BindIP, cfg.Listen.Port)

// 	if listenErr != nil {
// 		logger.Fatal(listenErr)
// 	}

// 	fileServer := http.FileServer(http.Dir("../../uploads/"))
// 	router.PathPrefix("/api/v1/uploads/").Handler(http.StripPrefix("/api/v1/uploads/", fileServer))

// 	c := cors.New(cors.Options{
// 		AllowedOrigins:   []string{"http://localhost:5173", "http://192.168.1.27:5173"},
// 		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
// 		AllowedHeaders:   []string{"Content-Type", "Authorization", "auth"},
// 		AllowCredentials: true,
// 		MaxAge:           300,
// 	})
// 	handler := c.Handler(router)

// 	server := &http.Server{
// 		Handler:      handler,
// 		WriteTimeout: 5000 * time.Second,
// 		ReadTimeout:  5000 * time.Second,
// 	}
// 	logger.Fatal(server.Serve(listener))
// }

package main

import (
    "cars/internal/config"
    handlermanager "cars/internal/handlers/manager"
    "cars/pkg/client/postgresql"
    "cars/pkg/logging"
    repeatable "cars/pkg/utils"
    "context"
    "fmt"
    "net"
    "net/http"
    "time"

    "github.com/gorilla/mux"
    "github.com/jackc/pgx/v4/pgxpool"
    "github.com/rs/cors"
)

func main() {
    cfg := config.GetConfig()
    logger := logging.GetLogger()
    postgresSQLClient, err := postgresql.NewClient(context.TODO(), 3, cfg.Storage)

    if err != nil {
        logger.Fatalf("%v", err)
    }

    err = repeatable.CrateDir()

    start(handlermanager.Manager(postgresSQLClient, logger), cfg, postgresSQLClient)
}

func start(router *mux.Router, cfg *config.Config, pGPool *pgxpool.Pool) {
    logger := logging.GetLogger()
    logger.Info("start application")

    var listener net.Listener
    var listenErr error

    logger.Info("listen tcp")
    listener, listenErr = net.Listen("tcp", fmt.Sprintf("%s:%s", cfg.Listen.BindIP, cfg.Listen.Port))
    logger.Infof("server is listening port %s:%s", cfg.Listen.BindIP, cfg.Listen.Port)

    if listenErr != nil {
        logger.Fatal(listenErr)
    }

    // --- REMOVED THE CONFLICTING STATIC FILE REGISTRATION HERE ---
    // The correct static file handler for "/uploads/" is already registered
    // inside the handlermanager.Manager function, which is correct!

    c := cors.New(cors.Options{
        // Allowed origins should include 'localhost:8000' or whatever port your frontend runs on
        // The frontend is running on localhost:8000 based on your screenshots.
        AllowedOrigins:   []string{"http://localhost:8000", "http://localhost:5173", "http://192.168.1.27:5173"},
        AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
        AllowedHeaders:   []string{"Content-Type", "Authorization", "auth"},
        AllowCredentials: true,
        MaxAge:           300,
    })
    
    // The CORS handler wraps the entire configured router, which is correct.
    handler := c.Handler(router) 

    server := &http.Server{
        Handler:      handler,
        WriteTimeout: 5000 * time.Second,
        ReadTimeout:  5000 * time.Second,
    }
    logger.Fatal(server.Serve(listener))
}