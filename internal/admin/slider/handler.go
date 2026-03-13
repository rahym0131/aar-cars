package slider

import (
	appresult2 "cars/internal/appresult"
	"cars/internal/handlers"
	"cars/pkg/functions"
	"cars/pkg/logging"
	"context"
	"encoding/json"
	"fmt"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io/ioutil"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

const (
	addSlider    = "/slider"
	getSlider    = "/slider"
	deleteSlider = "/slider"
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
	router.HandleFunc(addSlider, appresult2.MiddTokenChkSupAdmin(appresult2.Middleware(h.AddSlider))).Methods("POST")
	router.HandleFunc(getSlider, appresult2.MiddTokenChkSupAdmin(appresult2.Middleware(h.GetSlider))).Methods("GET")
	router.HandleFunc(deleteSlider, appresult2.MiddTokenChkSupAdmin(appresult2.Middleware(h.DeleteSlider))).Methods("DELETE")

}

func (h *handler) AddSlider(w http.ResponseWriter, r *http.Request) error {
	var user AddSlider

	user.UUID = r.FormValue("uuid")

	file, fileHeader, err := r.FormFile("image")
	fmt.Println(err)
	if err == nil {
		err, path := functions.HelloHandler("../../uploads/slider/", file, fileHeader, err)
		user.Image = path
		fmt.Println(err)
		fmt.Println(path)
	}

	data, err1 := h.repository.AddSlider(context.TODO(), user)
	fmt.Println(user, " <----user ")
	fmt.Println("data->", data)
	if err1 != nil {
		e := os.Remove("../../uploads/slider/" + user.Image)
		fmt.Println("err", data)
		if e != nil {
		}
		fmt.Println(err1)
		return appresult2.ErrInternalServer
	}
	if user.UUID != "" {
		if user.Image != "" {
			e := os.Remove("../../uploads/slider/" + data)
			fmt.Println("err2", data)
			if e != nil {
			}
		}
	}

	fi, err := os.Stat("../../uploads/slider/" + user.Image)
	if err != nil {
		return err
	}
	// get the size
	size := fi.Size()
	fmt.Println("SIZE file ---->>", size)

	successResult := appresult2.Success
	successResult.Data = data
	w.Header().Add(appresult2.HeaderContentTypeJson())
	err = json.NewEncoder(w).Encode(successResult)
	if err != nil {
		return err
	}

	return nil

}

func (h *handler) GetSlider(w http.ResponseWriter, r *http.Request) error {
	data, err := h.repository.GetSlider(context.TODO())
	if err != nil {
		fmt.Println("error handler: ", err)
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

func (h *handler) DeleteSlider(w http.ResponseWriter, r *http.Request) error {
	var slider Delete

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		fmt.Println("err: ", err)
		return appresult2.ErrMissingParam
	}

	err = json.Unmarshal(body, &slider)
	if err != nil {
		fmt.Println("err1212: ", err)
		return appresult2.ErrMissingParam
	}
	fmt.Println(err)
	path, err := h.repository.DeleteSlider(context.TODO(), slider)
	if err != nil {
		fmt.Println("err in deleting slider: ", err)
		return appresult2.ErrInternalServer
	}

	fmt.Println(path)

	delete := os.Remove("../../uploads/slider/" + path)
	if delete != nil {
		fmt.Println("sdsds", delete)
	}

	successResult := appresult2.Success
	successResult.Data = path
	w.Header().Add(appresult2.HeaderContentTypeJson())
	err = json.NewEncoder(w).Encode(successResult)
	if err != nil {
		return err
	}
	return nil
}
