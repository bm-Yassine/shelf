package main

import (
	"errors"
	"net/http"
	"net/mail"

	"server/db"
)

type registerRequest struct {
	Name     string `json:"name"`
	Password string `json:"password"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
}

type authResponse struct {
	User db.User `json:"user"`
	// the user's own contact details - fine to send to themselves
	Email string `json:"email"`
	Phone string `json:"phone"`
}

func (a *app) postRegister(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := decodeJSON(w, r, &req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Name = trimmed(req.Name)
	req.Email = trimmed(req.Email)
	req.Phone = trimmed(req.Phone)

	switch {
	case len(req.Name) < 3:
		errorJSON(w, http.StatusBadRequest, "username needs at least 3 characters")
		return
	case len(req.Name) > 30:
		errorJSON(w, http.StatusBadRequest, "username is too long")
		return
	case len(req.Password) < 8:
		errorJSON(w, http.StatusBadRequest, "password needs at least 8 characters")
		return
	case req.Email == "":
		errorJSON(w, http.StatusBadRequest, "an email is required - it is how traders reach you")
		return
	}

	if _, err := mail.ParseAddress(req.Email); err != nil {
		errorJSON(w, http.StatusBadRequest, "that email doesn't look right")
		return
	}

	user, err := a.store.CreateUser(req.Name, req.Password, req.Email, req.Phone)
	if err != nil {
		if errors.Is(err, db.ErrNameTaken) {
			errorJSON(w, http.StatusConflict, "that username is taken")
			return
		}
		errorJSON(w, http.StatusInternalServerError, "could not create the account")
		return
	}

	token, expires, err := a.store.NewSession(user.Id)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not start a session")
		return
	}
	a.setSessionCookie(w, token, expires)

	writeJSON(w, http.StatusCreated, authResponse{User: user, Email: user.Email, Phone: user.Phone})
}

type loginRequest struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (a *app) postLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(w, r, &req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, err := a.store.Authenticate(trimmed(req.Name), req.Password)
	if err != nil {
		// deliberately vague: don't reveal whether the username exists
		errorJSON(w, http.StatusUnauthorized, "wrong username or password")
		return
	}

	token, expires, err := a.store.NewSession(user.Id)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not start a session")
		return
	}
	a.setSessionCookie(w, token, expires)

	writeJSON(w, http.StatusOK, authResponse{User: user, Email: user.Email, Phone: user.Phone})
}

func (a *app) postLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		_ = a.store.DeleteSession(cookie.Value)
	}
	a.clearSessionCookie(w)
	writeJSON(w, http.StatusOK, map[string]string{"status": "logged out"})
}

// getMe tells the frontend who is logged in.
//
// Being logged out is a perfectly good answer here, not an error: it replies
// 200 with a null user. (Returning 401 made every anonymous visitor's browser
// log a failed request in the console.) Endpoints that actually need an
// account still answer 401 - see requireAuth.
func (a *app) getMe(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(r)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"user": nil})
		return
	}
	writeJSON(w, http.StatusOK, authResponse{User: user, Email: user.Email, Phone: user.Phone})
}

type profileRequest struct {
	Email string `json:"email"`
	Phone string `json:"phone"`
	Bio   string `json:"bio"`
}

func (a *app) patchProfile(w http.ResponseWriter, r *http.Request, user db.User) {
	var req profileRequest
	if err := decodeJSON(w, r, &req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Email = trimmed(req.Email)
	if req.Email == "" {
		errorJSON(w, http.StatusBadRequest, "an email is required")
		return
	}
	if _, err := mail.ParseAddress(req.Email); err != nil {
		errorJSON(w, http.StatusBadRequest, "that email doesn't look right")
		return
	}

	updated, err := a.store.UpdateProfile(user.Id, req.Email, trimmed(req.Phone), trimmed(req.Bio))
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not save your profile")
		return
	}
	writeJSON(w, http.StatusOK, authResponse{User: updated, Email: updated.Email, Phone: updated.Phone})
}
