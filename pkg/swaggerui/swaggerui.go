package swaggerui

import (
	"html/template"
	"net/http"
	"path/filepath"

	"github.com/ghodss/yaml"
	"github.com/labstack/echo/v5"
	swaggerFiles "github.com/swaggo/files/v2"
	"github.com/swaggo/swag"
)

// Handler serves Swagger UI assets, doc.json and doc.yaml for Echo v5.
func Handler(instanceName string) echo.HandlerFunc {
	if instanceName == "" {
		instanceName = swag.Name
	}

	index := template.Must(template.New("swagger_index.html").Parse(indexTemplate))

	return func(c *echo.Context) error {
		if c.Request().Method != http.MethodGet {
			return echo.NewHTTPError(http.StatusMethodNotAllowed, http.StatusText(http.StatusMethodNotAllowed))
		}

		path := c.Param("*")
		switch path {
		case "", "/":
			return c.Redirect(http.StatusMovedPermanently, "/swagger/index.html")
		case "index.html":
			c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")
			return index.Execute(c.Response(), map[string]string{"DocURL": "./doc.json"})
		case "doc.json":
			c.Response().Header().Set("Content-Type", "application/json; charset=utf-8")

			doc, err := swag.ReadDoc(instanceName)
			if err != nil {
				return err
			}

			_, err = c.Response().Write([]byte(doc))
			return err
		case "doc.yaml":
			c.Response().Header().Set("Content-Type", "text/plain; charset=utf-8")

			doc, err := swag.ReadDoc(instanceName)
			if err != nil {
				return err
			}

			raw, err := yaml.JSONToYAML([]byte(doc))
			if err != nil {
				return err
			}

			_, err = c.Response().Write(raw)
			return err
		default:
			switch filepath.Ext(path) {
			case ".css":
				c.Response().Header().Set("Content-Type", "text/css; charset=utf-8")
			case ".js":
				c.Response().Header().Set("Content-Type", "application/javascript")
			case ".png":
				c.Response().Header().Set("Content-Type", "image/png")
			case ".svg":
				c.Response().Header().Set("Content-Type", "image/svg+xml")
			}

			c.Request().URL.Path = path
			http.FileServer(http.FS(swaggerFiles.FS)).ServeHTTP(c.Response(), c.Request())
			return nil
		}
	}
}

const indexTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <title>Swagger UI</title>
  <link rel="stylesheet" type="text/css" href="./swagger-ui.css" />
  <link rel="icon" type="image/png" href="./favicon-32x32.png" sizes="32x32" />
  <link rel="icon" type="image/png" href="./favicon-16x16.png" sizes="16x16" />
  <style>
    html { box-sizing: border-box; overflow-y: scroll; }
    *, *:before, *:after { box-sizing: inherit; }
    body { margin: 0; background: #fafafa; }
  </style>
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="./swagger-ui-bundle.js" charset="UTF-8"></script>
  <script src="./swagger-ui-standalone-preset.js" charset="UTF-8"></script>
  <script>
    window.onload = function () {
      window.ui = SwaggerUIBundle({
        url: "{{ .DocURL }}",
        dom_id: '#swagger-ui',
        deepLinking: true,
        docExpansion: 'list',
        presets: [
          SwaggerUIBundle.presets.apis,
          SwaggerUIStandalonePreset
        ],
        layout: 'StandaloneLayout'
      });
    };
  </script>
</body>
</html>`
