package car

import (
	appresult2 "cars/internal/appresult"
	"cars/internal/handlers"
	"cars/pkg/functions"
	"crypto/rand"
	"cars/pkg/logging"
	"context"
	"github.com/chai2010/webp"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"io/ioutil"
	"mime/multipart"
	"os"
	"log"
	"net/http"
	"strconv"
	"path/filepath"
	"strings"
	"time"
	"github.com/gorilla/mux"
)

const (
	addCar    = "/car"
	getCar    = "/car"
	deleteCar = "/car"
)

type handler struct {
	logger     *logging.Logger
	repository Repository
}

func NewHandler(repository Repository, logger *logging.Logger) handlers.Handler {
	return &handler{
		repository: repository,
		logger:     logger,
	}
}

func (h *handler) Register(router *mux.Router) {
	router.HandleFunc(addCar, appresult2.MiddTokenChkSupAdmin(appresult2.Middleware(h.AddCar))).Methods("POST")
	router.HandleFunc(getCar, appresult2.MiddTokenChkSupAdmin(appresult2.Middleware(h.GetCar))).Methods("GET")
	router.HandleFunc(deleteCar, appresult2.MiddTokenChkSupAdmin(appresult2.Middleware(h.DeleteCar))).Methods("DELETE")
}


const (
	uploadDir      = "../../uploads/cars/"
	supportedTypes = "image/jpeg,image/png,image/gif"
)

func (h *handler) AddCar(w http.ResponseWriter, r *http.Request) error {
	var car AddCar

	// Parse all form values upfront
	if err := r.ParseMultipartForm(10 << 20); err != nil { // 10 MB limit
		return fmt.Errorf("failed to parse form data: %w", err)
	}

	car.UUID = r.FormValue("uuid")
	car.BrandId = r.FormValue("brand_id")
	car.ModelId = r.FormValue("model_id")
	car.ClassId = r.FormValue("class_id")
	car.Year = r.FormValue("year")
	car.Motor = r.FormValue("motor")
	car.Odometer = r.FormValue("odometer")
	car.DriveId = r.FormValue("drive_id")
	car.VinCode = r.FormValue("vin_code")
	car.Price = r.FormValue("price")
	car.LocationId = r.FormValue("location_id")
	car.Description = r.FormValue("description")
	car.PhoneNumber = r.FormValue("phone_number")

	// Correctly parse boolean values with error handling
	if changeStr := r.FormValue("change"); changeStr != "" {
		car.Change, _ = strconv.ParseBool(changeStr) // Ignoring error as false is a safe default
	}
	if creditStr := r.FormValue("credit"); creditStr != "" {
		car.Credit, _ = strconv.ParseBool(creditStr) // Ignoring error as false is a safe default
	}

	// Corrected line to handle multiple file uploads
	files := r.MultipartForm.File["photos"] // Capture the slice of files and error

	// Iterate over all the files and process them
	for _, fileHeader := range files {
		file, err2 := fileHeader.Open() // Open the file
		if err2 != nil {
			return fmt.Errorf("error opening photo file: %w", err2)
		}

		// Process and save each file, for example, using HelloHandler
		filename, err := functions.HelloHandler2("../../uploads/cars", file, fileHeader, err2)
		if err != nil {
			return fmt.Errorf("error uploading photo: %w", err)
		}
		
		// filepathh, err6 := functions.HelloHandler2("/uploads/cars", file, fileHeader, err2)
		// if err6 != nil {
		// 	return fmt.Errorf("error uploading photo: %w", err6)
		// }

		// Append the uploaded filename (path) to the car.Photos slice
		car.Photos = append(car.Photos, "/uploads/cars/" + fileHeader.Filename)
		fmt.Println("Uploaded photo filename:", filename)
	}

	damagedPhotos := r.MultipartForm.File["damaged_photos"]
	for _, fileHeader2 := range damagedPhotos {
		file2, err4 := fileHeader2.Open()
		if err4 != nil {
			return fmt.Errorf("error opening damaged photo file: %w", err4)
		}

		// Ensure filename2 is returned as a string
		filename2, err3 := functions.HelloHandler2("../../uploads/cars", file2, fileHeader2, err4)
		if err3 != nil {
			return fmt.Errorf("error uploading damaged photo: %w", err3)
		}

		// filepathh2, err6 := functions.HelloHandler2("/uploads/cars", file2, fileHeader2, err4)
		// if err6 != nil {
		// 	return fmt.Errorf("error uploading damaged photo: %w", err6)
		// }
	
		// Append the filename2 (string) to the car's DamagedPhotos slice
		car.DamagedPhotos = append(car.DamagedPhotos, "/uploads/cars/" + fileHeader2.Filename)
		fmt.Println("Uploaded damaged photo filename:", filename2)
	}


	file, fileHeader, err7 := r.FormFile("main_photo")
	fmt.Println(err7)
	if err7 == nil {
		contentType := fileHeader.Header.Get("Content-Type")
		if !isSupportedImageType(contentType) {
			return fmt.Errorf("unsupported image format: %s", contentType)
		}

		webpFilename := generateUniqueFilename(fileHeader.Filename) + ".webp"
		webpPath := filepath.Join(uploadDir, webpFilename)

		err7 = convertAndSaveToWebP(file, webpPath)
		if err7 != nil {
			fmt.Println("Error converting or saving image as WebP:", err7)
			return err7
		}

		car.MainPhoto = webpFilename
	}


	var uuid string
	var err error

	uuid, err = h.repository.AddCar(context.TODO(), car)

	if err != nil {
		log.Printf("Error processing car request: %v", err) 
		return appresult2.ErrInternalServer
	}

	successResult := appresult2.Success
	successResult.Data = uuid
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(successResult); err != nil {
		return err
	}

	return nil
}

func isSupportedImageType(contentType string) bool {
	supportedTypesList := strings.Split(supportedTypes, ",")
	for _, t := range supportedTypesList {
		if t == contentType {
			return true
		}
	}
	return false
}

func convertAndSaveToWebP(file multipart.File, outputPath string) error {
	img, _, err := image.Decode(file)
	if err != nil {
		return fmt.Errorf("error decoding image: %w", err)
	}

	outputFile, err := os.Create(outputPath)
	if err != nil {
		dir := filepath.Dir(outputPath)
		err := os.MkdirAll(dir, 0755)
		if err != nil {
			return fmt.Errorf("error creating directory: %w", err)
		}

		outputFile, err = os.Create(outputPath)
		if err != nil {
			return fmt.Errorf("error creating WebP output file: %w", err)
		}
	}
	defer outputFile.Close()

	err = webp.Encode(outputFile, img, nil) 
	if err != nil {
		return fmt.Errorf("error encoding image as WebP: %w", err)
	}

	return nil
}

func generateUniqueFilename(originalFilename string) string {
	randBytes := make([]byte, 8) // Generate 8 random bytes
	_, err := rand.Read(randBytes)
	if err != nil {
		fmt.Println("Error generating random bytes:", err)
		return originalFilename // Fallback to original filename
	}

	randStr := hex.EncodeToString(randBytes)

	timestamp := time.Now().Unix()
	uniqueFilename := fmt.Sprintf("%s_%d", randStr, timestamp)

	return uniqueFilename
}
func (h *handler) GetCar(w http.ResponseWriter, r *http.Request) error {
	data, err := h.repository.GetCar(context.TODO())
	if err != nil {
		return appresult2.ErrInternalServer
	}

	successResult := appresult2.Success
	successResult.Data = data
	w.Header().Add(appresult2.HeaderContentTypeJson())
	err = json.NewEncoder(w).Encode(successResult)
	if err != nil {
		return err
	}
	return nil
}

func (h *handler) DeleteCar(w http.ResponseWriter, r *http.Request) error {
	var brn Delete

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		fmt.Println("err: ", err)
		return appresult2.ErrMissingParam
	}

	err = json.Unmarshal(body, &brn)
	if err != nil {
		fmt.Println("errUnmarshalling :", err)
		return appresult2.ErrMissingParam
	}

	deleteFilePath, err := h.repository.DeleteCar(context.TODO(), brn)
	if err != nil {
		fmt.Println("err delete car: ", err)
		return appresult2.ErrInternalServer
	}

	fmt.Println("Delete file path:", deleteFilePath)

	successResult := appresult2.Success
	successResult.Data = deleteFilePath
	w.Header().Add(appresult2.HeaderContentTypeJson())
	err = json.NewEncoder(w).Encode(successResult)
	if err != nil {
		return err
	}
	return nil
}
