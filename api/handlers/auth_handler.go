package handlers

import (
	"fmt"
	"net/http"

	"github.com/0x-ximon/portman/api/repositories"
	"github.com/0x-ximon/portman/api/services"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthHandler struct {
	db     *pgxpool.Pool
	mailer *services.MailService
	cacher *services.CacheService
}

// Initiate is used for passkey verification. Create an auth session and sends a URL to be
// opened in a browser.
func (h *AuthHandler) Initiate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := services.GetLogger(ctx)

	session, err := services.GenerateSecret()
	if err != nil {
		logger.Error("secret generation failed", "error", err)
		SendFailure(w, http.StatusInternalServerError, codeInternal, "Something Went Wrong")
		return
	}

	url, err := services.GenerateURL(session)
	if err != nil {
		logger.Error("session generation failed", "error", err)
		SendFailure(w, http.StatusInternalServerError, codeInternal, "Something Went Wrong")
		return

	}

	otp, err := services.GenerateOTP(6)
	if err != nil {
		logger.Error("otp generation failed", "error", err)
		SendFailure(w, http.StatusInternalServerError, codeInternal, "Something Went Wrong")
		return
	}

	err = h.cacher.Set(ctx, session, otp)
	if err != nil {
		logger.Error("cacher set otp failed", "error", err)
		SendFailure(w, http.StatusInternalServerError, codeInternal, "Something Went Wrong")
		return
	}

	type Result struct {
		Session string `json:"session"`
		URL     string `json:"url"`
		OTP     string `json:"otp"`
	}

	result := Result{Session: session, URL: url.String(), OTP: otp}
	logger.Info("authentication initiated successfully", "session", session)
	SendSuccess(w, result)

}

func (h *AuthHandler) Validate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	repo := repositories.New(h.db)
	logger := services.GetLogger(ctx)

	_ = repo
	_ = logger

	fmt.Println("Validating")

	// type Credentials struct {
	// 	EmailAddress string `json:"email_address"`
	// 	OTP          string `json:"otp"`
	// }
	//
	// var params Credentials
	// if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
	// 	logger.Warn("failed to decode login body", "error", err)
	// 	SendFailure(w, http.StatusBadRequest, codeBadRequest, "Invalid request format")
	// 	return
	// }
	//
	//
	// if otp != params.OTP {
	// 	logger.Warn("invalid otp verification attempt", "email_address", params.EmailAddress, "otp", params.OTP)
	// 	SendFailure(w, http.StatusUnauthorized, codeUnauthorized, "Invalid OTP")
	// 	return
	// }
	//
	// user, err := repo.FindUserByEmail(ctx, params.EmailAddress)
	// if err != nil {
	// 	logger.Warn("failed to get user", "email", params.EmailAddress, "error", err)
	// 	SendFailure(w, http.StatusUnauthorized, codeUnauthorized, "invalid credentials")
	// 	return
	// }
	//
	// jwt, err := services.GenerateJWT(&user)
	// if err != nil {
	// 	logger.Error("failed to generate jwt", "error", err)
	// 	SendFailure(w, http.StatusInternalServerError, codeInternal, "An unexpected error occurred")
	// 	return
	// }
	//
	// if err := h.cacher.Rid(ctx, params.EmailAddress); err != nil {
	// 	logger.Error("failed to delete otp", "email_address", params.EmailAddress, "error", err)
	// 	SendFailure(w, http.StatusInternalServerError, codeInternal, "An unexpected error occurred")
	// 	return
	// }
	//
	// type Result struct {
	// 	ID  uuid.UUID `json:"id"`
	// 	JWT string    `json:"jwt"`
	// }
	//
	// result := Result{ID: user.ID, JWT: jwt}
	// logger.Info("otp verified successfully", "email_address", params.EmailAddress)
	// SendSuccess(w, result)
}

func (h *AuthHandler) Exchange(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	repo := repositories.New(h.db)
	logger := services.GetLogger(ctx)

	// TODO: Switch to asymmetric encryption and validate signature
	apiKey := r.Header.Get("X-API-KEY")
	if apiKey == "" {
		logger.Warn("api-key not set in headers")
		SendFailure(w, http.StatusBadRequest, codeBadRequest, "Missing X-API-KEY header")
		return
	}

	user, err := repo.FindUserByApiKey(ctx, &apiKey)
	if err != nil {
		logger.Warn("failed to get user", "error", err)
		SendFailure(w, http.StatusNotFound, codeNotFound, "user not found")
		return
	}

	jwt, err := services.GenerateJWT(&user)
	if err != nil {
		logger.Error("failed to generate jwt", "error", err)
		SendFailure(w, http.StatusInternalServerError, codeInternal, "An unexpected error occurred")
		return
	}

	type Result struct {
		ID  uuid.UUID `json:"id"`
		JWT string    `json:"jwt"`
	}

	result := Result{ID: user.ID, JWT: jwt}
	logger.Info("api-key exchanged successfully", "email_address", user.EmailAddress)
	SendSuccess(w, result)
}
