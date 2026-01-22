package handlers

import (
	"jetee/database"
	"jetee/models"

	"github.com/gofiber/fiber/v2"
)

func GetOLT(c *fiber.Ctx) error {
	olt, err := database.DB.Query("SELECT id, ip, name FROM olt")
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}
	defer olt.Close()
	var olts []models.OLT
	for olt.Next() {
		var o models.OLT
		olt.Scan(&o.ID, &o.IP, &o.Name)
		olts = append(olts, o)
	}
	return c.Status(200).JSON(olts)
}

func AddOLT(c *fiber.Ctx) error {
	olt := new(models.OLT)
	if err := c.BodyParser(olt); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": err.Error()})
	}
	_, err := database.DB.Exec("INSERT INTO olt (name, ip, user, pass) VALUES (?, ?, ?, ?)", olt.Name, olt.IP, olt.User, olt.Pass)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}
	return c.Status(201).JSON(fiber.Map{"message": "Successfuly add the OLT"})
}

func DeleteOLT(c *fiber.Ctx) error {
	id := c.Params("id")
	_, err := database.DB.Exec("DELETE FROM olt WHERE ID = ?", id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}
	return c.Status(200).JSON(fiber.Map{"message": "Successfuly delete the OLT"})
}
