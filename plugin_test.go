package likeable

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	gorestplugin "github.com/nicolasbonnici/gorest/plugin"
	"github.com/nicolasbonnici/gorest/pluginloader"
)

func TestInitializeDefaults(t *testing.T) {
	p := NewPlugin().(*LikeablePlugin)
	if err := p.Initialize(map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if !p.config.AllowAnonymous || p.config.PaginationLimit != 50 {
		t.Errorf("defaults lost: %+v", p.config)
	}
}

func TestInitializeRejectsWrongTypes(t *testing.T) {
	p := NewPlugin().(*LikeablePlugin)
	if err := p.Initialize(map[string]any{"enable_user_likes": "yes"}); err == nil {
		t.Fatal("a string enable_user_likes must be rejected")
	}
}

func TestInitializeRejectsInvalidConfig(t *testing.T) {
	p := NewPlugin().(*LikeablePlugin)
	if err := p.Initialize(map[string]any{"allowed_types": []any{"post", "post"}}); err == nil {
		t.Fatal("duplicate allowed_types must be rejected")
	}
}

// newLikeApp mounts the plugin through the loader in strict mode, so every
// test also proves the write routes pass the v0.8.0 guard check. A request's
// ?as= parameter plays the host's auth middleware.
func newLikeApp(t *testing.T, cfg map[string]any) *fiber.App {
	t.Helper()
	prev := pluginloader.StrictWriteGuards
	pluginloader.StrictWriteGuards = true
	t.Cleanup(func() { pluginloader.StrictWriteGuards = prev })

	cfg["database"] = newTestDB(t)
	p := NewPlugin().(*LikeablePlugin)
	if err := p.Initialize(cfg); err != nil {
		t.Fatal(err)
	}
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		if as := c.Query("as"); as != "" {
			c.Locals("user_id", as)
		}
		return c.Next()
	})
	registry := gorestplugin.NewPluginRegistry()
	registry.Register(p)
	if err := pluginloader.SetupPluginEndpoints(registry, app, app); err != nil {
		t.Fatal(err)
	}
	return app
}

func send(t *testing.T, app *fiber.App, method, path, body string) int {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode
}

func TestAnonymousLikeIsAcceptedByDefault(t *testing.T) {
	app := newLikeApp(t, map[string]any{})
	if got := send(t, app, fiber.MethodPost, "/likes", `{"likeable":"post","likeableId":"p1"}`); got != fiber.StatusCreated {
		t.Fatalf("anonymous like = %d, want 201", got)
	}
}

func TestAnonymousLikeIsRefusedWhenDisabled(t *testing.T) {
	app := newLikeApp(t, map[string]any{"allow_anonymous": false})
	if got := send(t, app, fiber.MethodPost, "/likes", `{"likeable":"post","likeableId":"p1"}`); got != fiber.StatusUnauthorized {
		t.Fatalf("anonymous like = %d, want 401", got)
	}
}

func TestLikeOfDisallowedTypeIsRejected(t *testing.T) {
	app := newLikeApp(t, map[string]any{})
	if got := send(t, app, fiber.MethodPost, "/likes", `{"likeable":"invoice","likeableId":"p1"}`); got != fiber.StatusBadRequest {
		t.Fatalf("disallowed type = %d, want 400", got)
	}
}

func TestUserLikesNeedOptIn(t *testing.T) {
	app := newLikeApp(t, map[string]any{})
	if got := send(t, app, fiber.MethodPost, "/likes", `{"likeable":"user","likeableId":"u1","likedId":"u1"}`); got != fiber.StatusBadRequest {
		t.Fatalf("user like without enable_user_likes = %d, want 400", got)
	}
}

func TestAnonymousUnlikeIsRefused(t *testing.T) {
	app := newLikeApp(t, map[string]any{})
	if got := send(t, app, fiber.MethodDelete, "/likes/whatever", ""); got != fiber.StatusUnauthorized {
		t.Fatalf("anonymous unlike = %d, want 401", got)
	}
}
