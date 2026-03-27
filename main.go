package main

import (
	"embed"
	"fmt"
	"mime"
	"net"
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
)

//go:embed files
var content embed.FS

func main() {
	port := "8080"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}

	ip := localIP()
	fmt.Printf("3x-ui Offline Mirror\n")
	fmt.Printf("  Local  : http://127.0.0.1:%s\n", port)
	fmt.Printf("  Network: http://%s:%s\n\n", ip, port)
	fmt.Printf("Install x-ui:\n  MIRROR_BASE_URL='http://%s:%s' XUI_SKIP_SSL=1 bash <(curl -Ls 'http://%s:%s/mhsanaei/3x-ui/master/install.sh')\n\n", ip, port, ip, port)

	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		StreamRequestBody:     true,
	})

	app.Get("/ip", func(c *fiber.Ctx) error {
		return c.SendString(c.IP())
	})

	app.Get("/*", serveFile)

	_ = app.Listen("0.0.0.0:" + port)
}

func serveFile(c *fiber.Ctx) error {
	fsPath := resolvePath(c.Path())
	if fsPath == "" {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"detail": "Not Found"})
	}

	data, err := content.ReadFile(fsPath)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"detail": "Not Found"})
	}

	c.Set(fiber.HeaderContentType, mimeFor(fsPath))
	return c.Send(data)
}

func resolvePath(urlPath string) string {
	parts := strings.Split(strings.Trim(urlPath, "/"), "/")
	cur := "files"

	for _, part := range parts {
		if part == "" {
			continue
		}
		entries, err := content.ReadDir(cur)
		if err != nil {
			return ""
		}
		matched := ""
		for _, e := range entries {
			if strings.EqualFold(e.Name(), part) {
				matched = e.Name()
				break
			}
		}
		if matched == "" {
			return ""
		}
		cur += "/" + matched
	}

	if cur == "files" {
		return ""
	}
	return cur
}

func mimeFor(p string) string {
	lower := strings.ToLower(p)
	switch {
	case strings.HasSuffix(lower, ".tar.gz"), strings.HasSuffix(lower, ".tgz"):
		return "application/gzip"
	case strings.HasSuffix(lower, ".sh"), strings.HasSuffix(lower, ".rc"):
		return "text/x-sh; charset=utf-8"
	}
	if t := mime.TypeByExtension(p[strings.LastIndex(p, "."):]); t != "" {
		return t
	}
	return "application/octet-stream"
}

func localIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "127.0.0.1"
	}
	defer conn.Close()
	return conn.LocalAddr().(*net.UDPAddr).IP.String()
}
