package user

import (
	appresult2 "cars/internal/appresult"
	"cars/internal/handlers"
	"cars/pkg/logging"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

const (
	getCar        = "/car"
		getCarId      = "/car_id/{uuid}"
	getCarCounter = "/car_counter"
	getSlider     = "/slider"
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
	router.HandleFunc(getCar, appresult2.Middleware(h.GetCar)).Methods("GET")
	router.HandleFunc(getCarId, appresult2.Middleware(h.GetCarID)).Methods("GET")
	router.HandleFunc(getCarCounter, appresult2.Middleware(h.GetCarCounter)).Methods("GET")
	router.HandleFunc(getSlider, appresult2.Middleware(h.GetSlider)).Methods("GET")
}

func (h *handler) GetCar(w http.ResponseWriter, r *http.Request) error {
	data, err := h.repository.GetCar(context.TODO())
	fmt.Println("succ")
	if err != nil {
		return appresult2.ErrInternalServer
	}

	successResult := appresult2.Success
	successResult.Data = data
	w.Header().Add(appresult2.HeaderContentTypeJson())
	err = json.NewEncoder(w).Encode(successResult)
	if err != nil {
		return appresult2.ErrInternalServer
	}
	return nil
}

func (h *handler) GetSlider(w http.ResponseWriter, r *http.Request) error {
	data, err := h.repository.GetSlider(context.TODO())
	fmt.Println("succ")
	if err != nil {
		return appresult2.ErrInternalServer
	}

	successResult := appresult2.Success
	successResult.Data = data
	w.Header().Add(appresult2.HeaderContentTypeJson())
	err = json.NewEncoder(w).Encode(successResult)
	if err != nil {
		return appresult2.ErrInternalServer
	}
	return nil
}

func (h *handler) GetCarID(w http.ResponseWriter, r *http.Request) error {
	//uuid := r.URL.Query().Get("uuid")
	var uuid GetCarID
	uuid.UUID = mux.Vars(r)["uuid"]
	fmt.Println("uuid=>", uuid)

	data, err := h.repository.GetCarID(context.TODO(), uuid)
	if err != nil {
		fmt.Println("error handler : ", err)
		return appresult2.ErrInternalServer
	}

	successResult := appresult2.Success
	successResult.Data = data
	w.Header().Add(appresult2.HeaderContentTypeJson())
	err = json.NewEncoder(w).Encode(successResult)
	if err != nil {
		return appresult2.ErrInternalServer
	}
	return nil
}

func (h *handler) GetCarCounter(w http.ResponseWriter, r *http.Request) error {
	data, err := h.repository.GetCarCounter(context.TODO())
	if err != nil {
		return appresult2.ErrInternalServer
	}

	successResult := appresult2.Success
	successResult.Data = data
	w.Header().Add(appresult2.HeaderContentTypeJson())
	err = json.NewEncoder(w).Encode(successResult)
	if err != nil {
		return appresult2.ErrInternalServer
	}
	return nil
}
