package adminweb

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/caioeverest/orpheus/eurydice/usecase"
	"github.com/caioeverest/orpheus/internal/domain"
)

type Handler struct {
	users  *usecase.ManageUsers
	assets http.Handler
	index  []byte
	setup  []byte
	log    *zap.Logger
}

func NewHandler(users *usecase.ManageUsers, log *zap.Logger) (*Handler, error) {
	sub, err := assetsFS()
	if err != nil {
		return nil, fmt.Errorf("opening admin assets: %w", err)
	}
	index, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		return nil, fmt.Errorf("reading admin index: %w", err)
	}
	setup, err := fs.ReadFile(sub, "setup.html")
	if err != nil {
		return nil, fmt.Errorf("reading setup page: %w", err)
	}
	return &Handler{
		users:  users,
		assets: http.FileServer(http.FS(sub)),
		index:  index,
		setup:  setup,
		log:    log,
	}, nil
}

func (h *Handler) Register(engine *gin.Engine) {
	engine.GET("/setup", h.serveSetup)
	engine.POST("/setup", h.createFirstUser)
	engine.GET("/admin", h.serveIndex)
	engine.GET("/admin/assets/*filepath", h.serveAsset)
}

// serveSetup serves the first-run form while the deployment has no accounts,
// and redirects to the admin login once one exists.
func (h *Handler) serveSetup(c *gin.Context) {
	needsSetup, err := h.users.NeedsSetup(c.Request.Context())
	if err != nil {
		h.fail(c, err)
		return
	}
	if !needsSetup {
		c.Redirect(http.StatusFound, "/admin")
		return
	}
	writeHTML(c, h.setup)
}

func (h *Handler) serveIndex(c *gin.Context) {
	needsSetup, err := h.users.NeedsSetup(c.Request.Context())
	if err != nil {
		h.fail(c, err)
		return
	}
	if needsSetup {
		c.Redirect(http.StatusFound, "/setup")
		return
	}
	writeHTML(c, h.index)
}

func (h *Handler) serveAsset(c *gin.Context) {
	http.StripPrefix("/admin/assets/", h.assets).ServeHTTP(c.Writer, c.Request)
}

func (h *Handler) createFirstUser(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		abort(c, http.StatusBadRequest, "invalid body")
		return
	}
	user, err := h.users.CreateFirst(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidState):
			abort(c, http.StatusConflict, "an account already exists — sign in instead")
		case errors.Is(err, domain.ErrUsernameTaken):
			abort(c, http.StatusConflict, "username already taken")
		case errors.Is(err, domain.ErrValidation):
			abort(c, http.StatusBadRequest, err.Error())
		default:
			h.fail(c, err)
		}
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": user.ID, "username": user.Username, "role": string(user.Role)})
}

func (h *Handler) fail(c *gin.Context, err error) {
	h.log.Error("admin request failed", zap.String("path", c.FullPath()), zap.Error(err))
	abort(c, http.StatusInternalServerError, "internal error")
}

func abort(c *gin.Context, status int, msg string) {
	c.AbortWithStatusJSON(status, gin.H{"error": msg})
}

func writeHTML(c *gin.Context, body []byte) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Status(http.StatusOK)
	_, _ = c.Writer.Write(body)
}
