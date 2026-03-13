package drive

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
	addDrive    = "/drive"
	getDrive    = "/drive"
	deleteDrive = "/drive"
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
	router.HandleFunc(addDrive, appresult2.MiddTokenChkSupAdmin(appresult2.Middleware(h.AddDrive))).Methods("POST")
	router.HandleFunc(getDrive, appresult2.MiddTokenChkSupAdmin(appresult2.Middleware(h.GetDrive))).Methods("GET")
	router.HandleFunc(deleteDrive, appresult2.MiddTokenChkSupAdmin(appresult2.Middleware(h.DeleteDrive))).Methods("DELETE")
}

func (h *handler) AddDrive(w http.ResponseWriter, r *http.Request) error {
	var gen AddDrive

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

	data, err1 := h.repository.AddDrive(context.TODO(), gen)
	fmt.Println("drive", data)
	if err1 != nil {
		fmt.Println("errrr- drive", err1)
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

func (h *handler) GetDrive(w http.ResponseWriter, r *http.Request) error {
	data, err := h.repository.GetDrive(context.TODO())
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

func (h *handler) DeleteDrive(w http.ResponseWriter, r *http.Request) error {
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

	deleteFilePath, err := h.repository.DeleteDrive(context.TODO(), brn)
	if err != nil {
		fmt.Println("err delete drive: ", err)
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
