package transport

import (
	"net/http"

	"github.com/nseve/music-catalog/internal/core/logger"
	"github.com/nseve/music-catalog/internal/core/transport/request"
	"github.com/nseve/music-catalog/internal/core/transport/response"
)

// Register godoc
// @Summary      Регистрация
// @Description  Создаёт нового пользователя с ролью customer.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      RegisterRequest  true  "Данные для регистрации"
// @Success      201      {object}  RegisterResponse
// @Failure      400      {object}  response.ErrorResponse  "Некорректное тело запроса, имя пользователя или email"
// @Failure      409      {object}  response.ErrorResponse  "Пользователь с таким именем или email уже существует"
// @Failure      500      {object}  response.ErrorResponse
// @Router       /auth/register [post]
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	var req RegisterRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode request body")
		return
	}

	created, err := h.authService.Register(ctx, req.Username, req.Email, req.Password)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to register user")
		return
	}

	responseHandler.JSONResponse(RegisterResponseFromDomain(created), http.StatusCreated)
}

// Login godoc
// @Summary      Вход
// @Description  Возвращает JWT access-токен. Передавайте его в заголовке Authorization: Bearer <token>.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      LoginRequest  true  "Учётные данные"
// @Success      200      {object}  LoginResponse
// @Failure      400      {object}  response.ErrorResponse  "Некорректное тело запроса"
// @Failure      401      {object}  response.ErrorResponse  "Неверный email или пароль"
// @Failure      500      {object}  response.ErrorResponse
// @Router       /auth/login [post]
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	var req LoginRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode request body")
		return
	}

	token, err := h.authService.Login(ctx, req.Email, req.Password)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to login")
		return
	}

	responseHandler.JSONResponse(LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
	}, http.StatusOK)
}
