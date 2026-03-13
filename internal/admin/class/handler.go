package class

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
	addClass    = "/class"
	getClass    = "/class"
	deleteClass = "/class"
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
	router.HandleFunc(addClass, appresult2.MiddTokenChkSupAdmin(appresult2.Middleware(h.AddClass))).Methods("POST")
	router.HandleFunc(getClass, appresult2.MiddTokenChkSupAdmin(appresult2.Middleware(h.GetClass))).Methods("GET")
	router.HandleFunc(deleteClass, appresult2.MiddTokenChkSupAdmin(appresult2.Middleware(h.DeleteClass))).Methods("DELETE")
}

func (h *handler) AddClass(w http.ResponseWriter, r *http.Request) error {
	var gen AddClass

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

	data, err1 := h.repository.AddClass(context.TODO(), gen)
	fmt.Println("class", data)
	if err1 != nil {
		fmt.Println("errrr- class", err1)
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

func (h *handler) GetClass(w http.ResponseWriter, r *http.Request) error {
	data, err := h.repository.GetClass(context.TODO())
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

func (h *handler) DeleteClass(w http.ResponseWriter, r *http.Request) error {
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

	deleteFilePath, err := h.repository.DeleteClass(context.TODO(), brn)
	if err != nil {
		fmt.Println("err delete class: ", err)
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
