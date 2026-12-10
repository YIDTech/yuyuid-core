package server

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"github.com/YIDTech/yuyuid-core/config"
	"github.com/YIDTech/yuyuid-core/middleware"
	"github.com/YIDTech/yuyuid-core/platform/keycloak"
	platformredis "github.com/YIDTech/yuyuid-core/platform/redis"
)

// Deps are the shared dependencies handed to every module when it is built.
type Deps struct {
	DB       *gorm.DB
	Redis    *platformredis.Client
	Cfg      *config.Config
	Verifier middleware.TokenVerifier
	Admin    *keycloak.AdminClient
}

// Module is anything that can mount its own routes onto a router group.
type Module interface {
	RegisterRoutes(r fiber.Router)
}

// ModuleFactory builds a module from the shared deps.
type ModuleFactory func(Deps) Module

var registry []ModuleFactory

// Register adds a module factory to the global registry.
func Register(f ModuleFactory) {
	registry = append(registry, f)
}

var models []any

// RegisterModel records GORM models so migrations can be generated from them.
func RegisterModel(m ...any) {
	models = append(models, m...)
}

// Models returns every registered GORM model.
func Models() []any {
	return models
}

func buildModules(d Deps) []Module {
	mods := make([]Module, 0, len(registry))
	for _, f := range registry {
		mods = append(mods, f(d))
	}
	return mods
}
