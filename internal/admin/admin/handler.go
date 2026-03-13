package admin

import (
	appresult2 "cars/internal/appresult"
	"cars/internal/config"
	"cars/internal/handlers"
	"cars/pkg/logging"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"
)

const (
	adminLogin = "/login"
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
	router.HandleFunc(adminLogin, appresult2.Middleware(h.AdminLogin)).Methods("POST")
}

func (h *handler) AdminLogin(w http.ResponseWriter, r *http.Request) error {
	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		fmt.Println("error AdminLogin body:", err)
		return appresult2.ErrMissingParam
	}

	adminLogin := AdminLogin{}
	errData := json.Unmarshal(body, &adminLogin)
	if errData != nil {
		fmt.Println("error AdminLogin:, ", errData)
		return appresult2.ErrMissingParam
	}

	data, err := h.repository.GetUserData(context.TODO(), adminLogin.Username)
	if err != nil {
		fmt.Println("Error h.repository.GetEmployeeData :", err)
		return appresult2.ErrInternalServer
	}

	if data.Username == "" {
		fmt.Println("Username not correct")
		w.WriteHeader(http.StatusUnauthorized)
		return nil
	}

	err = bcrypt.CompareHashAndPassword([]byte(data.Password), []byte(adminLogin.Password))
	if err != nil {
		fmt.Println("Password not correct", err)
		w.WriteHeader(http.StatusUnauthorized)
		return nil
	}
	tokenDTO := ""
	refreshTokenDTO := ""

	atClaims := jwt.MapClaims{}
	atClaims["uuid"] = data.UUID
	atClaims["role"] = data.Type
	atClaims["exp"] = time.Now().Add(time.Hour * 2).Unix()
	at := jwt.NewWithClaims(jwt.SigningMethodHS256, atClaims)

	cfg := config.GetConfig()
	tokenDTO, err = at.SignedString([]byte(cfg.JwtKey))
	if err != nil {
		fmt.Println("Token can not generate")
		w.WriteHeader(http.StatusUnauthorized)
		return nil
	}

	rtClaims := jwt.MapClaims{}
	rtClaims["uuid"] = data.UUID
	rtClaims["role"] = data.Type
	rtClaims["exp"] = time.Now().Add(time.Hour * 24 * 1).Unix()
	rt := jwt.NewWithClaims(jwt.SigningMethodHS256, rtClaims)

	refreshTokenDTO, err = rt.SignedString([]byte(cfg.JwtKey))
	if err != nil {
		fmt.Println("Refresh token can not generate")
		w.WriteHeader(http.StatusUnauthorized)
		return nil
	}

	successResult := appresult2.Success
	successResult.Data = ResultTokenDTO{
		UUID:         data.UUID,
		Token:        tokenDTO,
		RefreshToken: refreshTokenDTO,
		Type:         data.Type,
	}

	w.Header().Add(appresult2.HeaderContentTypeJson())
	err = json.NewEncoder(w).Encode(successResult)
	if err != nil {
		return err
	}
	return nil

}
