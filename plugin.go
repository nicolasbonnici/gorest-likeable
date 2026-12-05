package likeable

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nicolasbonnici/gorest-likeable/migrations"
	"github.com/nicolasbonnici/gorest/database"
	"github.com/nicolasbonnici/gorest/plugin"
)

const modulePath = "github.com/nicolasbonnici/gorest-likeable"

var (
	_ plugin.Plugin            = (*LikeablePlugin)(nil)
	_ plugin.EndpointSetup     = (*LikeablePlugin)(nil)
	_ plugin.ManifestProvider  = (*LikeablePlugin)(nil)
	_ plugin.MigrationProvider = (*LikeablePlugin)(nil)
	_ plugin.OpenAPIProvider   = (*LikeablePlugin)(nil)
)

type LikeablePlugin struct {
	config Config
	db     database.Database
}

func NewPlugin() plugin.Plugin {
	return &LikeablePlugin{}
}

func (p *LikeablePlugin) Name() string {
	return "likeable"
}

func (p *LikeablePlugin) Manifest() plugin.Manifest {
	return plugin.Manifest{
		Version: plugin.ModuleVersion(modulePath),
		GoREST:  ">=0.8.0 <0.9.0",
		WriteRoutes: []plugin.Route{
			{Method: fiber.MethodPost, Path: "/likes", Public: p.config.AllowAnonymous},
			// A batch lookup that reads like counts; POST only to carry the
			// id list in a body.
			{Method: fiber.MethodPost, Path: "/likes/state", Public: true},
			{Method: fiber.MethodPut, Path: "/likes/:id"},
			{Method: fiber.MethodDelete, Path: "/likes/:id"},
		},
	}
}

func (p *LikeablePlugin) Initialize(raw map[string]any) error {
	cfg, env, err := plugin.DecodeConfig[Config](raw)
	if err != nil {
		return err
	}
	cfg.Database = env.DB
	cfg.AuthMiddleware = env.AuthMiddleware()
	p.config, p.db = *cfg, env.DB
	return nil
}

func (p *LikeablePlugin) SetupEndpoints(router fiber.Router) error {
	if p.db == nil {
		return nil
	}

	RegisterRoutes(router, p.db, &p.config)
	return nil
}

func (p *LikeablePlugin) MigrationSource() any {
	return migrations.GetMigrations()
}

func (p *LikeablePlugin) MigrationDependencies() []string {
	return []string{"gorest-core-auth"}
}

func (p *LikeablePlugin) GetOpenAPIResources() []plugin.OpenAPIResource {
	return []plugin.OpenAPIResource{{
		Name:          "like",
		PluralName:    "likes",
		BasePath:      "/likes",
		Tags:          []string{"Likes"},
		ResponseModel: LikeResponseDTO{},
		CreateModel:   LikeCreateDTO{},
		UpdateModel:   LikeUpdateDTO{},
		Description:   "Like/unlike system for posts and comments",
	}}
}
