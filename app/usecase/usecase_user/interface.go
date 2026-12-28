package usecase_user

import "net/http"

type UseCase interface {
	DoLogin(w http.ResponseWriter, r *http.Request)
	DoLogout(w http.ResponseWriter, r *http.Request)
	VerifyToken(w http.ResponseWriter, r *http.Request)
}
