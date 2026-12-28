package v2

import (
	"log"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	openapi "github.com/traPtitech/trap-collection-server/src/handler/v2/openapi"
	"github.com/traPtitech/trap-collection-server/src/service"
)

type User struct {
	session     *Session
	oidcService service.OIDCV2
}

func NewUser(session *Session, oidcService service.OIDCV2) *User {
	return &User{
		session:     session,
		oidcService: oidcService,
	}
}

func (u *User) GetMe(c *echo.Context) error {
	session, err := u.session.get(c)
	if err != nil {
		log.Printf("error: failed to get session: %v\n", err)
		return echo.NewHTTPError(http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError))
	}

	authSession, err := u.session.getAuthSession(session)
	if err != nil {
		// middlewareでログイン済みなことは確認しているので、ここではエラーになりえないはず
		log.Printf("error: failed to get auth session: %v\n", err)
		return echo.NewHTTPError(http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError))
	}

	userInfo, err := u.oidcService.GetMe(c.Request().Context(), authSession)
	if err != nil {
		log.Printf("error: failed to get user info: %v\n", err)
		return echo.NewHTTPError(http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError))
	}

	return c.JSON(http.StatusOK, openapi.User{
		Id:   uuid.UUID(userInfo.GetID()),
		Name: string(userInfo.GetName()),
	})
}

func (u *User) GetUsers(c *echo.Context, _ openapi.GetUsersParams) error {
	session, err := u.session.get(c)
	if err != nil {
		log.Printf("error: failed to get session: %v\n", err)
		return echo.NewHTTPError(http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError))
	}

	authSession, err := u.session.getAuthSession(session)
	if err != nil {
		// middlewareでログイン済みなことは確認しているので、ここではエラーになりえないはず
		log.Printf("error: failed to get auth session: %v\n", err)
		return echo.NewHTTPError(http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError))
	}

	botParam := c.QueryParam("bot")
	includeBot := true
	if botParam != "" {
		includeBot, err = strconv.ParseBool(botParam)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, http.StatusText(http.StatusBadRequest))
		}
	}

	userInfos, err := u.oidcService.GetActiveUsers(c.Request().Context(), authSession, includeBot)
	if err != nil {
		log.Printf("error: failed to get user info: %v\n", err)
		return echo.NewHTTPError(http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError))
	}

	users := make([]*openapi.User, 0, len(userInfos))
	for _, userInfo := range userInfos {
		users = append(users, &openapi.User{
			Id:   uuid.UUID(userInfo.GetID()),
			Name: string(userInfo.GetName()),
		})
	}

	return c.JSON(http.StatusOK, users)
}
