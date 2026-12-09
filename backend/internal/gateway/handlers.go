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
	"strconv"
	"strings"
	"time"

	reservationpb "adventurers-inn.com/m/internal/proto/reservation"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

var (
	ErrNotFound                 = errors.New("record not found")
	uuidPattern                 = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	reservationRequestsPageSize = 10
)

type Store interface {
	List(ctx context.Context, table string) (json.RawMessage, error)
	ListReservationRequestsPage(ctx context.Context, offset, limit int, ascending bool) (json.RawMessage, int64, error)
	Get(ctx context.Context, table, idColumn, id string) (json.RawMessage, error)
	Create(ctx context.Context, table string, values map[string]any) (json.RawMessage, error)
	Update(ctx context.Context, table, idColumn, id string, values map[string]any) (json.RawMessage, error)
	Delete(ctx context.Context, table, idColumn, id string) error
}

type reservationRequestClient interface {
	GetReservationRequests(
		ctx context.Context,
		in *reservationpb.GetReservationRequestsRequest,
		opts ...grpc.CallOption,
	) (*reservationpb.GetReservationRequestsResponse, error)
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

func RegisterRoutes(routes gin.IRoutes, store Store, reservationService reservationRequestClient) {
	registerResource(routes, store, tourists)
	registerResource(routes, store, managers)
	registerPropertyList(routes, store)
	registerReservationList(routes, store)
	registerReservationRequestsPage(routes, store)
	registerReservationRequestList(routes, reservationService)
}

func registerPropertyList(routes gin.IRoutes, store Store) {
	routes.GET("/properties", func(c *gin.Context) {
		var isRented *bool
		if value := c.Query("is_rented"); value != "" {
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "is_rented must be a boolean"})
				return
			}
			isRented = &parsed
		}

		result, err := store.List(c.Request.Context(), "properties")
		if err != nil {
			writeStoreError(c, "properties", "list", err)
			return
		}
		if isRented != nil || strings.TrimSpace(c.Query("type")) != "" {
			result, err = filterProperties(result, isRented, c.Query("type"))
			if err != nil {
				writeStoreError(c, "properties", "filter", err)
				return
			}
		}
		c.Data(http.StatusOK, "application/json; charset=utf-8", result)
	})
}

func filterProperties(data json.RawMessage, isRented *bool, propertyType string) (json.RawMessage, error) {
	var properties []map[string]json.RawMessage
	if err := json.Unmarshal(data, &properties); err != nil {
		return nil, fmt.Errorf("decode property list: %w", err)
	}

	propertyType = strings.TrimSpace(propertyType)
	filtered := make([]map[string]json.RawMessage, 0, len(properties))
	for _, property := range properties {
		if isRented != nil {
			var availability bool
			if err := json.Unmarshal(property["availability"], &availability); err != nil {
				return nil, fmt.Errorf("decode property availability: %w", err)
			}
			if *isRented == availability {
				continue
			}
		}

		if propertyType != "" {
			var currentType string
			if err := json.Unmarshal(property["type"], &currentType); err != nil {
				continue
			}
			if !strings.EqualFold(strings.TrimSpace(currentType), propertyType) {
				continue
			}
		}

		filtered = append(filtered, property)
	}

	result, err := json.Marshal(filtered)
	if err != nil {
		return nil, fmt.Errorf("encode filtered property list: %w", err)
	}
	return result, nil
}

func registerReservationList(routes gin.IRoutes, store Store) {
	routes.GET("/reservations", func(c *gin.Context) {
		result, err := store.List(c.Request.Context(), "rented_properties")
		if err != nil {
			writeStoreError(c, "reservations", "list", err)
			return
		}
		c.Data(http.StatusOK, "application/json; charset=utf-8", result)
	})
}

func registerReservationRequestsPage(routes gin.IRoutes, store Store) {
	routes.GET("/reservation-requests", func(c *gin.Context) {
		page := 1
		if value := c.Query("page"); value != "" {
			parsed, err := strconv.Atoi(value)
			if err != nil || parsed < 1 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "page must be a positive integer"})
				return
			}
			page = parsed
		}
		sortDirection := strings.ToLower(strings.TrimSpace(c.Query("sort")))
		if sortDirection == "" {
			sortDirection = "desc"
		}
		if sortDirection != "asc" && sortDirection != "desc" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "sort must be asc or desc"})
			return
		}
		maxPage := (int(^uint(0)>>1)-(reservationRequestsPageSize-1))/reservationRequestsPageSize + 1
		if page > maxPage {
			c.JSON(http.StatusBadRequest, gin.H{"error": "page is too large"})
			return
		}

		offset := (page - 1) * reservationRequestsPageSize
		requests, total, err := store.ListReservationRequestsPage(
			c.Request.Context(),
			offset,
			reservationRequestsPageSize,
			sortDirection == "asc",
		)
		if err != nil {
			writeStoreError(c, "reservation requests", "list page", err)
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"requests":  requests,
			"page":      page,
			"page_size": reservationRequestsPageSize,
			"sort":      sortDirection,
			"total":     total,
		})
	})
}

func registerReservationRequestList(routes gin.IRoutes, reservationService reservationRequestClient) {
	handler := func(c *gin.Context) {
		reservationID, ok := readID(c)
		if !ok {
			return
		}
		if reservationService == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "reservation service is unavailable"})
			return
		}

		ctx := c.Request.Context()
		if token := bearerTokenFromContext(ctx); token != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
		}
		response, err := reservationService.GetReservationRequests(
			ctx,
			&reservationpb.GetReservationRequestsRequest{ReservationId: reservationID},
		)
		if err != nil {
			switch status.Code(err) {
			case codes.InvalidArgument:
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid reservation id"})
			case codes.NotFound:
				c.JSON(http.StatusNotFound, gin.H{"error": "reservation not found"})
			default:
				log.Printf("gateway: reservation requests lookup failed: %v", err)
				c.JSON(http.StatusBadGateway, gin.H{"error": "reservation service request failed"})
			}
			return
		}
		if response == nil || response.GetStatus() == nil {
			log.Printf("gateway: reservation service returned no status for request lookup")
			c.JSON(http.StatusBadGateway, gin.H{"error": "reservation service returned an invalid response"})
			return
		}
		if response.GetStatus().GetHttpStatus() != http.StatusOK {
			httpStatus := int(response.GetStatus().GetHttpStatus())
			if httpStatus < 400 || httpStatus > 599 {
				httpStatus = http.StatusBadGateway
			}
			c.JSON(httpStatus, gin.H{"error": response.GetStatus().GetHttpMessage()})
			return
		}
		requests := response.GetRequests()
		if requests == nil {
			requests = []*reservationpb.ReservationRequest{}
		}
		c.JSON(http.StatusOK, requests)
	}

	routes.GET("/reservation-requests/:id", handler)
	routes.GET("/reservations/:id/requests", handler)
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
