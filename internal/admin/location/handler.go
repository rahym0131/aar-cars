package location

import (
	appresult2 "cars/internal/appresult"
	"cars/internal/handlers"
	"cars/pkg/logging"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"

	"github.com/gorilla/mux"
)

const (
	addLocation    = "/location"
	getLocation    = "/location"
	deleteLocation = "/location"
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
	router.HandleFunc(addLocation, appresult2.MiddTokenChkSupAdmin(appresult2.Middleware(h.AddLocation))).Methods("POST")
	router.HandleFunc(getLocation, appresult2.MiddTokenChkSupAdmin(appresult2.Middleware(h.GetLocation))).Methods("GET")
	router.HandleFunc(deleteLocation, appresult2.MiddTokenChkSupAdmin(appresult2.Middleware(h.DeleteLocation))).Methods("DELETE")
}

func (h *handler) AddLocation(w http.ResponseWriter, r *http.Request) error {
	var gen AddLocation

	body, errBody := ioutil.ReadAll(r.Body)
	if errBody != nil {
		fmt.Println(errBody)
		return appresult2.ErrMissingParam
	}
	errData := json.Unmarshal(body, &gen)

	if errData != nil {
		fmt.Println(errData)
		return appresult2.ErrInternalServer
	}

	data, err1 := h.repository.AddLocation(context.TODO(), gen)
	fmt.Println("location", data)
	if err1 != nil {
		fmt.Println("errrr- location", err1)
		return appresult2.ErrInternalServer
	}

	successResult := appresult2.Success
	successResult.Data = data
	w.Header().Add(appresult2.HeaderContentTypeJson())
	err := json.NewEncoder(w).Encode(successResult)
	if err != nil {
		return err
	}
	return nil
}

func (h *handler) GetLocation(w http.ResponseWriter, r *http.Request) error {
	data, err := h.repository.GetLocation(context.TODO())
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

func (h *handler) DeleteLocation(w http.ResponseWriter, r *http.Request) error {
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

	deleteFilePath, err := h.repository.DeleteLocation(context.TODO(), brn)
	if err != nil {
		fmt.Println("err delete location: ", err)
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
