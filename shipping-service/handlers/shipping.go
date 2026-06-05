package handlers

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

func GetShipments(c *echo.Context) error {
	return (*c).JSON(http.StatusOK, map[string]interface{}{"shipments": []string{}})
}

func PostShipment(c *echo.Context) error {
	return (*c).JSON(http.StatusCreated, map[string]interface{}{"status": "created"})
}
