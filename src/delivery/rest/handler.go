package restEngine

import (
	"net/http"
	"strconv"
	"time"

	service "bidire/src/service"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func Start(port string, store *service.MemoryStore) error {
	e := echo.New()

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	// SET
	e.POST("/fokon/:key/:value/:ttl", func(c *echo.Context) error {
		key := c.Param("key")
		value := c.Param("value")

		ttl, err := strconv.ParseInt(c.Param("ttl"), 10, 64)
		if err != nil || ttl < 0 {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "invalid TTL",
			})
		}

		if ttl > int64((1<<63-1)/int64(time.Minute)) {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "TTL is too large",
			})
		}

		store.Set(key, value, time.Duration(ttl)*time.Minute)

		return c.JSON(http.StatusOK, map[string]string{
			"message": "OK",
		})
	})

	// GET
	e.GET("/vigir/:key", func(c *echo.Context) error {
		key := c.Param("key")

		value, ok := store.Get(key)
		if !ok {
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": "key not found",
			})
		}

		return c.JSON(http.StatusOK, map[string]string{
			"key":   key,
			"value": string(value),
		})
	})

	// MSET
	e.POST("/sfokon", func(c *echo.Context) error {
		var items map[string]string

		if err := c.Bind(&items); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "invalid request body",
			})
		}

		if len(items) == 0 {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "empty items",
			})
		}

		data := make(map[string][]byte, len(items))

		for key, value := range items {
			data[key] = []byte(value)
		}

		store.MSet(data)

		return c.JSON(http.StatusOK, map[string]string{
			"message": "OK",
		})
	})

	// MGET
	e.POST("/svigir", func(c *echo.Context) error {
		var keys []string

		if err := c.Bind(&keys); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "invalid request body",
			})
		}

		if len(keys) == 0 {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "keys are required",
			})
		}

		result := store.MGet(keys...)

		values := make([]any, len(keys))

		for i, key := range keys {
			value, ok := result[key]
			if !ok {
				values[i] = nil
				continue
			}

			values[i] = string(value)
		}

		return c.JSON(http.StatusOK, map[string]any{
			"values": values,
		})
	})

	// TTLGET
	e.GET("/ttl/:key", func(c *echo.Context) error {
		key := c.Param("key")

		ttl, ok := store.TTLGet(key)
		if !ok {
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": "key not found or has no TTL",
			})
		}

		return c.JSON(http.StatusOK, map[string]any{
			"key": key,
			"ttl": ttl.String(),
		})
	})

	e.GET("/storage", func(c *echo.Context) error {
		snapshot := store.Storage()

		result := make(map[string]any, len(snapshot))

		for key, entry := range snapshot {
			result[key] = map[string]any{
				"value": string(entry.Value),
				"ttl":   entry.TTL.String(),
			}
		}

		return c.JSON(http.StatusOK, result)
	})
	return e.Start(":" + port)
}
