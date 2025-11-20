package auth

import (
	"errors"

	"webservice/api/response"
	"webservice/config"
	"webservice/model"
	"webservice/service/authService"
	"webservice/service/authService/permission"

	"github.com/labstack/echo"
)

// UserForm struct.
type UserForm struct {
	Token string      `json:"token"`
	User  interface{} `json:"user"`
}

// Init inits authorization apis
// @Title Auth
// @Description Auth's router group.
func Init(parentRoute *echo.Group) {
	// init admin
	initAdmin(parentRoute)
	// init user
	initUser(parentRoute)

	parentRoute.POST("/forgotPassword", forgotPassword)
	parentRoute.POST("/verifyCode", verifyCode)

	route := parentRoute.Group("/me")
	//	route.Use(middleware.JWT([]byte(config.AuthTokenKey)))
	route.GET("", readMe)
}

func initAdmin(parentRoute *echo.Group) {
	// admin auth
	parentRoute.POST("/admin/login", loginAdmin)
	parentRoute.POST("/admin/register", registerAdmin)
}

func initUser(parentRoute *echo.Group) {
	// user auth
	parentRoute.POST("/user/login", loginUser)
	parentRoute.POST("/user/register", registerUser)
	parentRoute.POST("/user/facebook/login", loginUserWithFacebook)
}

// @Title forgotPassword
// @Description Forgot Password.
// @Accept  json
// @Produce	json
// @Param   email       form   string   true	"Email."
// @Param   role        form   string   true	"Client role."
// @Success 200 {object} string					"Returns result message"
// @Failure 400 {object} response.BasicResponse "err.email.read"
// @Resource /forgotPassword
// @Router /forgotPassword [post]
func forgotPassword(c echo.Context) error {
	v := &model.Verify{}
	if err := c.Bind(&v); err != nil {
		return response.KnownErrJSON(c, "err.verify.bind", err)
	}
	email := v.Email
	role := v.Role

	// handle forgot password
	if ok := authService.SendVerifyCode(email, role, config.EmailMethod); !ok {
		return response.KnownErrJSON(c, "err.email.read", errors.New("Email is not existed"))
	}
	return response.SuccessJSON(c, "Server has sent email to you. Please check your email and reset password.")
}

// @Title verifyCode
// @Description Verify code.
// @Accept  json
// @Produce	json
// @Param   email       form   string   true	"User Email."
// @Param   role        form   string   true	"Client role."
// @Param   code        form   string   true	"Veryfy code."
// @Success 200 {object} {object}				"Returns token to reset password"
// @Failure 400 {object} response.BasicResponse "err.email.verify"
// @Failure 400 {object} response.BasicResponse "err.user.read"
// @Resource /verifyCode
// @Router /verifyCode [post]
func verifyCode(c echo.Context) error {
	v := &model.Verify{}
	if err := c.Bind(&v); err != nil {
		return response.KnownErrJSON(c, "err.verify.bind", err)
	}
	email := v.Email
	code := v.Code
	role := v.Role

	// check email with verify code
	objid, result, err := authService.CheckVerifyCode(email, code, role)
	if err != nil {
		return response.KnownErrJSON(c, "err.email.verify", err)
	}

	// Generate encoded token and send it as response.
	t, err := permission.GenerateToken(objid, role)
	if err != nil {
		return response.KnownErrJSON(c, "err.auth.token", err)
	}

	return response.SuccessInterface(c, UserForm{t, result})
}

// @Title readMe
// @Description Read self profile information.
// @Accept  json
// @Produce	json
// @Success 200 {object} {object}				"Returns self profile information"
// @Failure 400 {object} response.BasicResponse "err.profile.read"
// @Resource /me
// @Router /me [get]
func readMe(c echo.Context) error {
	objid, role := permission.InfoFromToken(c)
	// read user by objid from token
	result, err := authService.ReadMe(objid, role)
	if err != nil {
		return response.KnownErrJSON(c, "err.profile.read", err)
	}

	return response.SuccessInterface(c, result)
}
