package model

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
	addModel    = "/model"
	getModel    = "/model"
	deleteModel = "/model"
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
	router.HandleFunc(addModel, appresult2.MiddTokenChkSupAdmin(appresult2.Middleware(h.AddModel))).Methods("POST")
	router.HandleFunc(getModel, appresult2.MiddTokenChkSupAdmin(appresult2.Middleware(h.GetModel))).Methods("GET")
	router.HandleFunc(deleteModel, appresult2.MiddTokenChkSupAdmin(appresult2.Middleware(h.DeleteModel))).Methods("DELETE")
}

func (h *handler) AddModel(w http.ResponseWriter, r *http.Request) error {
	var gen AddModel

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

	data, err1 := h.repository.AddModel(context.TODO(), gen)
	fmt.Println("model", data)
	if err1 != nil {
		fmt.Println("errrr- model", err1)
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

func (h *handler) GetModel(w http.ResponseWriter, r *http.Request) error {
	data, err := h.repository.GetModel(context.TODO())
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

func (h *handler) DeleteModel(w http.ResponseWriter, r *http.Request) error {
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

	deleteFilePath, err := h.repository.DeleteModel(context.TODO(), brn)
	if err != nil {
		fmt.Println("err delete model: ", err)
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
