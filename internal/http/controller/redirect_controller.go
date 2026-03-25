package controller

import (
	"adserver/internal/domain"
	"adserver/internal/usecase"
	"strconv"
	"strings"

	fiber "github.com/gofiber/fiber/v2"
)

// RedirectController handles all ad-related HTTP requests.
type RedirectController struct {
	adService *usecase.AdService
}

func NewRedirectController(adService *usecase.AdService) *RedirectController {
	return &RedirectController{
		adService: adService,
	}
}

// Index returns a simple status message for the root endpoint.
// @Summary Service Status
// @Description Returns a simple message to check if the server is running.
// @Produce plain
// @Success 200 {string} string "Ad Redirect Server is Running!"
// @Router / [get]
func (ctrl *RedirectController) Index(c *fiber.Ctx) error {
	return c.SendString("Ad Redirect Server is Running!\nUse /r for redirects and /stats for stats.")
}

// Stats returns the current state and clicks for all campaigns.
// @Summary Campaign Statistics
// @Description Returns a list of all active campaigns with their current click counts and targeting.
// @Produce json
// @Success 200 {array} domain.Campaign
// @Router /stats [get]
func (ctrl *RedirectController) Stats(c *fiber.Ctx) error {
	campaigns := ctrl.adService.GetStats()
	return c.JSON(campaigns)
}

// Redirect processes the ad request, runs filters and auction, and redirects.
// @Summary Perform Ad Redirect
// @Description Selects the best campaign for the user and redirects them to the click URL.
// @Param country query string false "ISO Country Code Override (e.g. US, UA)"
// @Param browser query string false "Browser Name Override (e.g. Chrome, Firefox)"
// @Success 302 {string} string "Redirecting to Offer..."
// @Header 302 {string} Location "The winning campaign's URL"
// @Failure 204 "No matching campaign found"
// @Router /r [get]
func (ctrl *RedirectController) Redirect(c *fiber.Ctx) error {
	ip := c.Get("X-Forwarded-For")
	if ip == "" {
		ip = c.IP()
	} else if parts := strings.Split(ip, ","); len(parts) > 0 {
		ip = strings.TrimSpace(parts[0])
	}

	userAgent := c.Get("User-Agent")

	// Query params for testing override detected values
	countryOverride := c.Query("country")
	browserOverride := c.Query("browser")

	winner := ctrl.adService.SelectAd(ip, userAgent, countryOverride, browserOverride)

	if winner == nil {
		return c.SendStatus(fiber.StatusNoContent)
	}

	return c.Redirect(winner.ClickURL, fiber.StatusFound)
}

// CreateCampaign creates a new ad campaign.
// @Summary Create Campaign
// @Description Adds a new campaign to the database.
// @Accept json
// @Produce json
// @Security AdminKey
// @Param campaign body domain.Campaign true "Campaign Object"
// @Success 201 {object} domain.Campaign
// @Failure 401 {object} map[string]string
// @Router /campaigns [post]
func (ctrl *RedirectController) CreateCampaign(c *fiber.Ctx) error {
	campaign := new(domain.Campaign)
	if err := c.BodyParser(campaign); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	ctrl.adService.CreateCampaign(campaign)
	return c.Status(fiber.StatusCreated).JSON(campaign)
}

// DeleteCampaign removes a campaign by ID.
// @Summary Delete Campaign
// @Description Removes a campaign from the database by its ID.
// @Security AdminKey
// @Param id path int true "Campaign ID"
// @Success 204 "No Content"
// @Failure 401 {object} map[string]string
// @Router /campaigns/{id} [delete]
func (ctrl *RedirectController) DeleteCampaign(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID format"})
	}

	if err := ctrl.adService.DeleteCampaign(id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete campaign"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
