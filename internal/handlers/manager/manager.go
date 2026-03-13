package handlermanager

import (
    "cars/internal/admin/admin"
    admindb "cars/internal/admin/admin/db"
    "cars/internal/admin/brand"
    branddb "cars/internal/admin/brand/db"
    "cars/internal/admin/car"
    cardb "cars/internal/admin/car/db"
    client_car "cars/internal/client/user" // Alias remains client_car
    "cars/internal/admin/class"
    classdb "cars/internal/admin/class/db"
    "cars/internal/admin/drive"
    drivedb "cars/internal/admin/drive/db"
    "cars/internal/admin/location"
    locationdb "cars/internal/admin/location/db"
    "cars/internal/admin/model"
    modeldb "cars/internal/admin/model/db"
    "cars/internal/admin/slider"
    sliderdb "cars/internal/admin/slider/db"
    "cars/internal/client/user"
    userdb "cars/internal/client/user/db"
    
    "cars/pkg/logging"

    "github.com/gorilla/mux"
    "github.com/jackc/pgx/v4/pgxpool"
    "net/http" 
    
    "strings" 
)

const (
    adminURL  = "/api/admin"
    clientURL = "/api/client"
    staticURL = "/uploads/" 
    // NEW CLEAN PATH FOR IMAGES:
    imageRoute = "/image/"
)

// ... (staticFileFixer function remains the same) ...

func staticFileFixer(fs http.Handler) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        fs.ServeHTTP(w, r)
        
        filePath := r.URL.Path
        contentType := ""
        
        if strings.HasSuffix(filePath, ".png") {
            contentType = "image/png"
        } else if strings.HasSuffix(filePath, ".jpg") || strings.HasSuffix(filePath, ".jpeg") {
            contentType = "image/jpeg"
        }
        
        if contentType != "" {
            w.Header().Set("Content-Type", contentType)
        }
    }
}


func Manager(client *pgxpool.Pool, logger *logging.Logger) *mux.Router {

    router := mux.NewRouter().StrictSlash(true)

    // --- Repositories (Initialized once) ---
    // ... (All repository initializations remain the same) ...
    adminRepository := admindb.NewRepository(client, logger)
    brandRepository := branddb.NewRepository(client, logger)
    carRepository := cardb.NewRepository(client, logger)
    classRepository := classdb.NewRepository(client, logger)
    driveRepository := drivedb.NewRepository(client, logger)
    locationRepository := locationdb.NewRepository(client, logger)
    modelRepository := modeldb.NewRepository(client, logger)
    sliderRepository := sliderdb.NewRepository(client, logger)
    clientRepository := userdb.NewRepository(client, logger)


    const staticURL = "/uploads/" // Browser requests this prefix

    // CRITICAL FIX: Set the serving directory to the project root (./).
    // This is necessary because the FileServer often looks relative to the CWD,
    // and we want it to find the 'uploads' folder immediately.
    localDir := http.Dir("./") 
    
    // Now, we must change what we strip. The browser sends /uploads/cars/file.webp.
    // The FileServer needs to see: ./uploads/cars/file.webp
    // To achieve this, we strip nothing or use a dedicated clean handler.
    
    // Let's stick to the simplest, most robust method:
    fs := http.FileServer(localDir) // Do NOT strip the prefix
    
    // Register the handler. Since we aren't stripping the prefix, the FileServer 
    // looks for the full path: [ProjectRoot]/uploads/cars/file.webp
    router.PathPrefix(staticURL).Handler(fs) 
    // You must ensure the staticFileFixer wrapper is still applied here if needed.
    // Example: router.PathPrefix(staticURL).Handler(staticFileFixer(fs))
    adminRouter := router.PathPrefix(adminURL).Subrouter()

    adminHandler := admin.NewHandler(adminRepository, logger)
    adminHandler.Register(adminRouter)

    adminCarHandler := car.NewHandler(carRepository, logger)
    adminCarHandler.Register(adminRouter) 

    classHandler := class.NewHandler(classRepository, logger)
    classHandler.Register(adminRouter)
    // ... (rest of admin handlers) ...
    brandHandler := brand.NewHandler(brandRepository, logger)
    brandHandler.Register(adminRouter)

    locationHandler := location.NewHandler(locationRepository, logger)
    locationHandler.Register(adminRouter)

    modelHandler := model.NewHandler(modelRepository, logger)
    modelHandler.Register(adminRouter)

    sliderHandler := slider.NewHandler(sliderRepository, logger)
    sliderHandler.Register(adminRouter)

    driveHandler := drive.NewHandler(driveRepository, logger)
    driveHandler.Register(adminRouter)


    clientRouter := router.PathPrefix(clientURL).Subrouter()

    clientHandler := user.NewHandler(clientRepository, logger)
    clientHandler.Register(clientRouter)

    clientCarHandler := client_car.NewHandler(clientRepository, logger) 
    clientCarHandler.Register(clientRouter) 
    
    return router
}