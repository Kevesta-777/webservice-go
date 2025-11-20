// @APIVersion 1.0.0
// @Title gogo API
// @Description gogo API usually works as expected. But sometimes its not true
// @Contact tiandage719@outlook.com
// @TermsOfServiceUrl http://google.com/
// @License BSD
// @LicenseUrl http://opensource.org/licenses/BSD-2-Clause
// @BasePath http://127.0.0.1:8000/api/v1
// @SubApi Auth management API [/]
// @SubApi Admins management API [/admins]
// @SubApi Users management API [/users]
// @SubApi Upload management API [/upload]

package api

import (
	v1 "webservice/api/v1"
	"webservice/api/v1/auth"
	"webservice/config"

	"github.com/labstack/echo"
)

// RouteAPI contains router groups for API
func RouteAPI(parentRoute *echo.Echo) {
	route := parentRoute.Group(config.APIURL)
	{
		auth.Init(route)

		v1.InitAdmins(route)
		v1.InitUsers(route)
		v1.InitUpload(route)
		v1.InitRole(route)
		v1.InitURLGroup(route)
		// working api
		v1.InitNodes(route)
	}
}
