package handlers

import (
	"embed"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

//go:embed openapi.json
var openAPISpec embed.FS

func (h *Handler) OpenAPI(c *fiber.Ctx) error {
	data, err := openAPISpec.ReadFile("openapi.json")
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": fiber.Map{"code": "internal_error", "message": "openapi spec not found"},
		})
	}
	c.Set("Content-Type", "application/json")
	return c.Send(data)
}

func (h *Handler) Docs(c *fiber.Ctx) error {
	html := `<!DOCTYPE html>
<html>
<head>
  <title>WilayahID API Docs</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    SwaggerUIBundle({ url: '/v1/openapi.json', dom_id: '#swagger-ui' });
  </script>
</body>
</html>`
	c.Set("Content-Type", "text/html")
	return c.SendString(html)
}
