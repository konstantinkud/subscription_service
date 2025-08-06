package handlers

import (
	"net/http"
	"time"

	"subscription_service/database"
	"subscription_service/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CreateSubscription создает новую подписку.
// @Summary Создать подписку
// @Description Создает запись подписки
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body models.Subscription true "Подписка" example(
//
//	{
//	  "service_name": "Yandex Plus",
//	  "price": 400,
//	  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
//	  "start_date": "07-2025",
//	  "end_date": "12-2025"
//	})
//
// @Success 201 {object} models.Subscription
// @Failure 400 {object} map[string]string "error"
// @Router /subscriptions/ [post]
func CreateSubscription(c *gin.Context) {
	var input struct {
		ServiceName string  `json:"service_name" binding:"required"`
		Price       int     `json:"price" binding:"required"`
		UserID      string  `json:"user_id" binding:"required"`
		StartDate   string  `json:"start_date" binding:"required"`
		EndDate     *string `json:"end_date"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	uid, err := uuid.Parse(input.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
		return
	}

	startDate, err := time.Parse("01-2006", input.StartDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start_date format must be MM-YYYY"})
		return
	}
	startDate = time.Date(startDate.Year(), startDate.Month(), 1, 0, 0, 0, 0, time.UTC)

	var endDate *time.Time
	if input.EndDate != nil {
		d, err := time.Parse("01-2006", *input.EndDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "end_date format must be MM-YYYY"})
			return
		}
		d = time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC)
		endDate = &d
	}

	sub := models.Subscription{
		ServiceName: input.ServiceName,
		Price:       input.Price,
		UserID:      uid,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	if err := database.DB.Create(&sub).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create subscription"})
		return
	}

	c.JSON(http.StatusCreated, sub)
}

// GetAllSubscriptions возвращает список всех подписок.
// @Summary Получить список подписок
// @Description Возвращает все подписки
// @Tags subscriptions
// @Produce json
// @Success 200 {array} models.Subscription
// @Router /subscriptions/ [get]
func GetAllSubscriptions(c *gin.Context) {
	var subs []models.Subscription
	if err := database.DB.Find(&subs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch subscriptions"})
		return
	}
	c.JSON(http.StatusOK, subs)
}

// GetSubscriptionByID возвращает подписку по ID.
// @Summary Получить подписку по ID
// @Description Возвращает подписку по её ID
// @Tags subscriptions
// @Produce json
// @Param id path int true "ID подписки" example(1)
// @Success 200 {object} models.Subscription
// @Failure 404 {object} map[string]string "error"
// @Router /subscriptions/{id} [get]
func GetSubscriptionByID(c *gin.Context) {
	id := c.Param("id")

	var sub models.Subscription
	if err := database.DB.First(&sub, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "subscription not found"})
		return
	}

	c.JSON(http.StatusOK, sub)
}

// UpdateSubscription обновляет подписку по ID.
// @Summary Обновить подписку
// @Description Обновляет данные подписки по ID (частичное обновление)
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path int true "ID подписки" example(1)
// @Param subscription body object true "Поля для обновления" example(
// {
//   "service_name": "Netflix",
//   "price": 800,
//   "start_date": "06-2025",
//   "end_date": "11-2025"
// })
// @Success 200 {object} models.Subscription
// @Failure 400 {object} map[string]string "error"
// @Failure 404 {object} map[string]string "error"
// @Router /subscriptions/{id} [put]

func UpdateSubscription(c *gin.Context) {
	id := c.Param("id")

	var sub models.Subscription
	if err := database.DB.First(&sub, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "subscription not found"})
		return
	}

	var input struct {
		ServiceName *string `json:"service_name"`
		Price       *int    `json:"price"`
		StartDate   *string `json:"start_date"` // MM-YYYY
		EndDate     *string `json:"end_date"`   // MM-YYYY or null
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.ServiceName != nil {
		sub.ServiceName = *input.ServiceName
	}
	if input.Price != nil {
		sub.Price = *input.Price
	}
	if input.StartDate != nil {
		d, err := time.Parse("01-2006", *input.StartDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_date format (MM-YYYY)"})
			return
		}
		sub.StartDate = time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC)
	}
	if input.EndDate != nil {
		if *input.EndDate == "" {
			sub.EndDate = nil
		} else {
			d, err := time.Parse("01-2006", *input.EndDate)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end_date format (MM-YYYY)"})
				return
			}
			t := time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC)
			sub.EndDate = &t
		}
	}

	if err := database.DB.Save(&sub).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update subscription"})
		return
	}

	c.JSON(http.StatusOK, sub)
}

// DeleteSubscription удаляет подписку по ID.
// @Summary Удалить подписку
// @Description Удаляет подписку по ID
// @Tags subscriptions
// @Param id path int true "ID подписки" example(1)
// @Success 204 "No Content"
// @Failure 404 {object} map[string]string "error"
// @Router /subscriptions/{id} [delete]
func DeleteSubscription(c *gin.Context) {
	id := c.Param("id")

	var sub models.Subscription
	if err := database.DB.First(&sub, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "subscription not found"})
		return
	}

	if err := database.DB.Delete(&sub).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete subscription"})
		return
	}

	c.Status(http.StatusNoContent)
}

// GetTotalCost считает суммарную стоимость подписок за период с фильтрацией.
// @Summary Подсчет общей стоимости подписок
// @Description Возвращает сумму подписок за указанный период с фильтрацией по user_id и service_name
// @Tags subscriptions
// @Produce json
// @Param start query string true "Начало периода в формате MM-YYYY" example("06-2025")
// @Param end query string true "Конец периода в формате MM-YYYY" example("08-2025")
// @Param user_id query string false "UUID пользователя" example("60601fee-2bf1-4721-ae6f-7636e79a0cba")
// @Param service_name query string false "Название сервиса" example("Netflix")
// @Success 200 {object} map[string]int "{"total": 2400}"
// @Failure 400 {object} map[string]string "error"
// @Router /subscriptions/total [get]
func GetTotalCost(c *gin.Context) {
	startStr := c.Query("start")
	endStr := c.Query("end")

	if startStr == "" || endStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start and end are required in format MM-YYYY"})
		return
	}

	startDate, err := time.Parse("01-2006", startStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start date format"})
		return
	}
	endDate, err := time.Parse("01-2006", endStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end date format"})
		return
	}
	startDate = time.Date(startDate.Year(), startDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	endDate = time.Date(endDate.Year(), endDate.Month(), 1, 0, 0, 0, 0, time.UTC)

	query := database.DB.Model(&models.Subscription{})

	if userID := c.Query("user_id"); userID != "" {
		if _, err := uuid.Parse(userID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id format"})
			return
		}
		query = query.Where("user_id = ?", userID)
	}

	if serviceName := c.Query("service_name"); serviceName != "" {
		query = query.Where("service_name = ?", serviceName)
	}

	query = query.Where("start_date <= ?", endDate).
		Where("end_date IS NULL OR end_date >= ?", startDate)

	var subs []models.Subscription
	if err := query.Find(&subs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
		return
	}

	total := 0
	for _, sub := range subs {
		subStart := maxDate(sub.StartDate, startDate)
		subEnd := endDate
		if sub.EndDate != nil && sub.EndDate.Before(endDate) {
			subEnd = *sub.EndDate
		}

		months := diffMonths(subStart, subEnd)
		total += sub.Price * months
	}

	c.JSON(http.StatusOK, gin.H{"total": total})
}

// вспомогательная функция для выбора максимальной даты
func maxDate(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

// считает количество месяцев между start и end включительно
func diffMonths(start, end time.Time) int {
	years := end.Year() - start.Year()
	months := int(end.Month()) - int(start.Month())
	count := years*12 + months + 1 // +1, чтобы включительно

	if count < 0 {
		return 0
	}
	return count
}
