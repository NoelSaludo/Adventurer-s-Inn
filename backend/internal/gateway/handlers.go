package gateway

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

var (
	ErrNotFound = errors.New("record not found")
	uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

type Store interface {
	List(ctx context.Context, table string) (json.RawMessage, error)
	Get(ctx context.Context, table, idColumn, id string) (json.RawMessage, error)
	Create(ctx context.Context, table string, values map[string]any) (json.RawMessage, error)
	Update(ctx context.Context, table, idColumn, id string, values map[string]any) (json.RawMessage, error)
	Delete(ctx context.Context, table, idColumn, id string) error
}

type fieldSpec struct {
	required bool
}

type resource struct {
	collection string
	table      string
	idColumn   string
	fields     map[string]fieldSpec
}

var tourists = resource{
	collection: "tourists",
	table:      "travelers",
	idColumn:   "traveler_id",
	fields: map[string]fieldSpec{
		"first_name":          {required: true},
		"last_name":           {required: true},
		"physical_address":    {},
		"phone_number":        {},
		"profile_picture_url": {},
	},
}

var managers = resource{
	collection: "managers",
	table:      "managers",
	idColumn:   "manager_id",
	fields: map[string]fieldSpec{
		"first_name": {required: true},
		"last_name":  {required: true},
	},
}

func RegisterRoutes(routes gin.IRoutes, store Store) {
	registerResource(routes, store, tourists)
	registerResource(routes, store, managers)
}

func registerResource(routes gin.IRoutes, store Store, definition resource) {
	routes.GET("/"+definition.collection, func(c *gin.Context) {
		result, err := store.List(c.Request.Context(), definition.table)
		if err != nil {
			writeStoreError(c, definition.collection, "list", err)
			return
		}
		c.Data(http.StatusOK, "application/json; charset=utf-8", result)
	})

	routes.POST("/"+definition.collection, func(c *gin.Context) {
		values, err := decodeValues(c.Request.Body, definition, false)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		id, err := newUUID()
		if err != nil {
			log.Printf("gateway: generate %s id failed: %v", definition.collection, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to create record"})
			return
		}
		values[definition.idColumn] = id
		values["created_at"] = time.Now().UTC()

		result, err := store.Create(c.Request.Context(), definition.table, values)
		if err != nil {
			writeStoreError(c, definition.collection, "create", err)
			return
		}
		c.Data(http.StatusCreated, "application/json; charset=utf-8", result)
	})

	itemPath := "/" + definition.collection + "/:id"
	routes.GET(itemPath, func(c *gin.Context) {
		id, ok := readID(c)
		if !ok {
			return
		}
		result, err := store.Get(c.Request.Context(), definition.table, definition.idColumn, id)
		if errors.Is(err, ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		if err != nil {
			writeStoreError(c, definition.collection, "get", err)
			return
		}
		c.Data(http.StatusOK, "application/json; charset=utf-8", result)
	})

	routes.PUT(itemPath, func(c *gin.Context) {
		id, ok := readID(c)
		if !ok {
			return
		}
		values, err := decodeValues(c.Request.Body, definition, true)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		result, err := store.Update(c.Request.Context(), definition.table, definition.idColumn, id, values)
		if errors.Is(err, ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		if err != nil {
			writeStoreError(c, definition.collection, "update", err)
			return
		}
		c.Data(http.StatusOK, "application/json; charset=utf-8", result)
	})

	routes.DELETE(itemPath, func(c *gin.Context) {
		id, ok := readID(c)
		if !ok {
			return
		}
		err := store.Delete(c.Request.Context(), definition.table, definition.idColumn, id)
		if errors.Is(err, ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		if err != nil {
			writeStoreError(c, definition.collection, "delete", err)
			return
		}
		c.Status(http.StatusNoContent)
	})
}

func decodeValues(body io.Reader, definition resource, replace bool) (map[string]any, error) {
	decoder := json.NewDecoder(body)
	var input map[string]json.RawMessage
	if err := decoder.Decode(&input); err != nil {
		return nil, fmt.Errorf("invalid JSON body: %w", err)
	}
	if input == nil {
		return nil, errors.New("request body must be a JSON object")
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return nil, errors.New("request body must contain a single JSON object")
	}

	values := make(map[string]any, len(definition.fields))
	for key, raw := range input {
		spec, ok := definition.fields[key]
		if !ok {
			return nil, fmt.Errorf("unknown field %q", key)
		}
		if string(raw) == "null" {
			if spec.required {
				return nil, fmt.Errorf("%s is required", key)
			}
			values[key] = nil
			continue
		}

		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, fmt.Errorf("%s must be a string", key)
		}
		if spec.required {
			value = strings.TrimSpace(value)
			if value == "" {
				return nil, fmt.Errorf("%s is required", key)
			}
		}
		values[key] = value
	}

	for key, spec := range definition.fields {
		if _, ok := values[key]; !ok {
			if spec.required {
				return nil, fmt.Errorf("%s is required", key)
			}
			if replace {
				values[key] = nil
			}
		}
	}

	return values, nil
}

func readID(c *gin.Context) (string, bool) {
	id := c.Param("id")
	if !uuidPattern.MatchString(id) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id must be a UUID"})
		return "", false
	}
	return id, true
}

func newUUID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", value[0:4], value[4:6], value[6:8], value[8:10], value[10:16]), nil
}

func writeStoreError(c *gin.Context, collection, operation string, err error) {
	log.Printf("gateway: %s %s failed: %v", operation, collection, err)
	c.JSON(http.StatusBadGateway, gin.H{"error": "database request failed"})
}
