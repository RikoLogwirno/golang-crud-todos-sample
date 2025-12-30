package todos

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type Handlers struct {
	repo *Repo
}

type updateReq struct {
	Title *string `json:"title"`
	Done *bool `json:"done"`
}

func NewHandlers(repo *Repo) *Handlers {
	return &Handlers{repo: repo}
}

func (h *Handlers) Register(r fiber.Router) {
	r.Post("/todos", h.Create)
	r.Get("/todos", h.List)
	r.Get("/todos/:id", h.Get)
	r.Put("/todos/:id", h.Update)
	r.Delete("/todos/:id", h.Delete)
}

type createReq struct {
	Title string `json:"title"`
}

func (h *Handlers) Create(c *fiber.Ctx) error {
	var req createReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid json"})
	}
	req.Title = strings.TrimSpace((req.Title))
	if req.Title == "" {
		return c.Status(400).JSON(fiber.Map{"error": "title is required"})
	}
	t := &Todo{
		ID: uuid.NewString(),
		Title: req.Title,
		Done: false,
	}
	if err := h.repo.Create(c.Context(), t); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "db error"})
	}
	return c.Status(201).JSON(t)
}

func (h *Handlers) List(c *fiber.Ctx) error {
	items, err := h.repo.List(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(items)
}

func (h *Handlers) Get(c *fiber.Ctx) error {
	id := c.Params("id")
	t, err := h.repo.Get(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(t)
}

func (h *Handlers) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	var req updateReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid json"})
	}
	if req.Title != nil {
		trim := strings.TrimSpace(*req.Title)
		req.Title = &trim
		if trim == "" {
			return c.Status(400).JSON(fiber.Map{"error": "title cannot be empty"})
		}
	}
	t, err := h.repo.Update(c.Context(), id, req.Title, req.Done)
	if err != nil {
			return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(t)
}

func (h *Handlers) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.repo.Delete(c.Context(), id); err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.SendStatus(204)
}