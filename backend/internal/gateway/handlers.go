package gateway

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log"
	"math"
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

const (
	maxPropertyImageCount       = 5
	maxPropertyImageSize        = 10 << 20
	maxPropertyImageRequestSize = 52 << 20
)

type propertyImageUploader interface {
	UploadPropertyImage(ctx context.Context, userID, contentType string, data []byte) (string, error)
}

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
	registerPropertyImageUploads(routes, store)
	registerReservationList(routes, store)
	registerPaymentList(routes, store)
	registerReservationRequestsPage(routes, store)
	registerReservationRequestList(routes, reservationService)
}

func registerPropertyImageUploads(routes gin.IRoutes, store Store) {
	routes.POST("/property-images", func(c *gin.Context) {
		userID, ok := AuthenticatedUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authenticated user is required"})
			return
		}
		uploader, ok := store.(propertyImageUploader)
		if !ok {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "image storage is unavailable"})
			return
		}

		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxPropertyImageRequestSize)
		multipartReader, err := c.Request.MultipartReader()
		if err != nil {
			writePropertyImageRequestError(c, err)
			return
		}

		type imageUpload struct {
			data        []byte
			contentType string
		}
		images := make([]imageUpload, 0, maxPropertyImageCount)
		for {
			part, err := multipartReader.NextPart()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				writePropertyImageRequestError(c, err)
				return
			}
			if part.FormName() != "files" || part.FileName() == "" {
				_ = part.Close()
				c.JSON(http.StatusBadRequest, gin.H{"error": "request must contain image files in the files field"})
				return
			}
			if len(images) >= maxPropertyImageCount {
				_ = part.Close()
				c.JSON(http.StatusBadRequest, gin.H{"error": "no more than 5 images may be uploaded"})
				return
			}

			data, err := io.ReadAll(io.LimitReader(part, maxPropertyImageSize+1))
			closeErr := part.Close()
			if err != nil {
				writePropertyImageRequestError(c, err)
				return
			}
			if closeErr != nil {
				writePropertyImageRequestError(c, closeErr)
				return
			}
			if len(data) == 0 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "image files cannot be empty"})
				return
			}
			if len(data) > maxPropertyImageSize {
				c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "each image must be 10 MB or smaller"})
				return
			}

			contentType, err := propertyImageContentType(data)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			images = append(images, imageUpload{data: data, contentType: contentType})
		}
		if len(images) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "at least one image file is required"})
			return
		}

		urls := make([]string, 0, len(images))
		for _, image := range images {
			imageURL, err := uploader.UploadPropertyImage(
				c.Request.Context(),
				userID,
				image.contentType,
				image.data,
			)
			if err != nil {
				log.Printf("gateway: property image upload failed: %v", err)
				c.JSON(http.StatusBadGateway, gin.H{"error": "unable to upload property image"})
				return
			}
			urls = append(urls, imageURL)
		}
		c.JSON(http.StatusOK, gin.H{"urls": urls})
	})
}

func writePropertyImageRequestError(c *gin.Context, err error) {
	var maxBytesError *http.MaxBytesError
	if errors.As(err, &maxBytesError) {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "image upload request is too large"})
		return
	}
	c.JSON(http.StatusBadRequest, gin.H{"error": "invalid image upload request"})
}

func propertyImageContentType(data []byte) (string, error) {
	detected := http.DetectContentType(data)
	switch detected {
	case "image/jpeg", "image/png", "image/gif":
		_, format, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || (format != "jpeg" && format != "png" && format != "gif") {
			return "", errors.New("file must be a valid JPEG, PNG, GIF, or WebP image")
		}
		return detected, nil
	case "image/webp":
		if len(data) < 12 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
			return "", errors.New("file must be a valid JPEG, PNG, GIF, or WebP image")
		}
		return detected, nil
	default:
		return "", errors.New("only JPEG, PNG, GIF, and WebP images are supported")
	}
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

	routes.POST("/properties", func(c *gin.Context) {
		managerID, ok := AuthenticatedManagerID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authenticated manager is required"})
			return
		}

		values, err := decodePropertyValues(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		manager, err := store.Get(c.Request.Context(), "managers", "manager_id", managerID)
		if errors.Is(err, ErrNotFound) {
			c.JSON(http.StatusForbidden, gin.H{"error": "no manager record is visible to this account"})
			return
		}
		if err != nil {
			writeStoreError(c, "manager", "resolve property owner", err)
			return
		}
		var managerRecord struct {
			ID int64 `json:"id"`
		}
		if err := json.Unmarshal(manager, &managerRecord); err != nil || managerRecord.ID <= 0 {
			log.Printf("gateway: resolve property owner returned an invalid manager record")
			c.JSON(http.StatusBadGateway, gin.H{"error": "unable to resolve property owner"})
			return
		}

		propertyID, err := newUUID()
		if err != nil {
			log.Printf("gateway: generate property id failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "unable to create property"})
			return
		}
		values["property_id"] = propertyID
		values["manager_id"] = managerRecord.ID
		values["created_at"] = time.Now().UTC()

		result, err := store.Create(c.Request.Context(), "properties", values)
		if err != nil {
			writeStoreError(c, "properties", "create", err)
			return
		}
		c.Data(http.StatusCreated, "application/json; charset=utf-8", result)
	})

	routes.GET("/properties/:id", func(c *gin.Context) {
		propertyID, ok := readID(c)
		if !ok {
			return
		}
		property, ok := loadOwnedProperty(c, store, propertyID)
		if !ok {
			return
		}
		c.Data(http.StatusOK, "application/json; charset=utf-8", property)
	})

	routes.PUT("/properties/:id", func(c *gin.Context) {
		propertyID, ok := readID(c)
		if !ok {
			return
		}
		if _, ok := loadOwnedProperty(c, store, propertyID); !ok {
			return
		}
		values, err := decodePropertyValues(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		result, err := store.Update(c.Request.Context(), "properties", "property_id", propertyID, values)
		if errors.Is(err, ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "property not found"})
			return
		}
		if err != nil {
			writeStoreError(c, "properties", "update", err)
			return
		}
		c.Data(http.StatusOK, "application/json; charset=utf-8", result)
	})

	routes.DELETE("/properties/:id", func(c *gin.Context) {
		propertyID, ok := readID(c)
		if !ok {
			return
		}
		if _, ok := loadOwnedProperty(c, store, propertyID); !ok {
			return
		}
		if err := store.Delete(c.Request.Context(), "properties", "property_id", propertyID); errors.Is(err, ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "property not found"})
		} else if err != nil {
			writeStoreError(c, "properties", "delete", err)
		} else {
			c.Status(http.StatusNoContent)
		}
	})
}

func loadOwnedProperty(c *gin.Context, store Store, propertyID string) (json.RawMessage, bool) {
	managerID, ok := AuthenticatedManagerID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authenticated manager is required"})
		return nil, false
	}
	manager, err := store.Get(c.Request.Context(), "managers", "manager_id", managerID)
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusForbidden, gin.H{"error": "no manager record is visible to this account"})
		return nil, false
	}
	if err != nil {
		writeStoreError(c, "manager", "resolve property owner", err)
		return nil, false
	}
	var managerRecord struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(manager, &managerRecord); err != nil || managerRecord.ID <= 0 {
		log.Printf("gateway: resolve property owner returned an invalid manager record")
		c.JSON(http.StatusBadGateway, gin.H{"error": "unable to resolve property owner"})
		return nil, false
	}

	property, err := store.Get(c.Request.Context(), "properties", "property_id", propertyID)
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "property not found"})
		return nil, false
	}
	if err != nil {
		writeStoreError(c, "properties", "get", err)
		return nil, false
	}
	var propertyRecord struct {
		ManagerID int64 `json:"manager_id"`
	}
	if err := json.Unmarshal(property, &propertyRecord); err != nil || propertyRecord.ManagerID <= 0 {
		log.Printf("gateway: property lookup returned an invalid owner record")
		c.JSON(http.StatusBadGateway, gin.H{"error": "unable to verify property owner"})
		return nil, false
	}
	if propertyRecord.ManagerID != managerRecord.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "property is not owned by this manager"})
		return nil, false
	}
	return property, true
}

type createPropertyInput struct {
	Type         string   `json:"type"`
	Title        string   `json:"title"`
	Description  *string  `json:"description"`
	Address      string   `json:"address"`
	Rate         *float64 `json:"rate"`
	Amenities    []string `json:"amenities"`
	Availability *bool    `json:"availability"`
	Occupancy    *int     `json:"occupancy"`
	TPReference  string   `json:"tp_reference"`
	ImageURL     []string `json:"image_url"`
}

func decodePropertyValues(body io.Reader) (map[string]any, error) {
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	var input createPropertyInput
	if err := decoder.Decode(&input); err != nil {
		return nil, fmt.Errorf("invalid property body: %w", err)
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return nil, errors.New("request body must contain a single JSON object")
	}

	input.Type = strings.TrimSpace(input.Type)
	input.Title = strings.TrimSpace(input.Title)
	input.Address = strings.TrimSpace(input.Address)
	if input.Type == "" {
		return nil, errors.New("type is required")
	}
	if input.Title == "" {
		return nil, errors.New("title is required")
	}
	if input.Address == "" {
		return nil, errors.New("address is required")
	}
	if input.Rate == nil {
		return nil, errors.New("rate is required")
	}
	if math.IsNaN(*input.Rate) || math.IsInf(*input.Rate, 0) || *input.Rate < 0 {
		return nil, errors.New("rate must be a non-negative number")
	}

	availability := true
	if input.Availability != nil {
		availability = *input.Availability
	}
	occupancy := 0
	if input.Occupancy != nil {
		occupancy = *input.Occupancy
	}
	if occupancy < 0 || occupancy > math.MaxInt16 {
		return nil, errors.New("occupancy must be between 0 and 32767")
	}

	var description any
	if input.Description != nil && strings.TrimSpace(*input.Description) != "" {
		description = strings.TrimSpace(*input.Description)
	}
	amenities := cleanPropertyValues(input.Amenities)
	imageURLs := cleanPropertyValues(input.ImageURL)

	return map[string]any{
		"type":         input.Type,
		"title":        input.Title,
		"description":  description,
		"address":      input.Address,
		"rate":         *input.Rate,
		"amenities":    amenities,
		"availability": availability,
		"occupancy":    occupancy,
		"tp_reference": strings.TrimSpace(input.TPReference),
		"image_url":    imageURLs,
	}, nil
}

func cleanPropertyValues(values []string) []string {
	cleaned := make([]string, 0, len(values))
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			cleaned = append(cleaned, value)
		}
	}
	return cleaned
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

func registerPaymentList(routes gin.IRoutes, store Store) {
	routes.GET("/payments", func(c *gin.Context) {
		result, err := store.List(c.Request.Context(), "payments")
		if err != nil {
			writeStoreError(c, "payments", "list", err)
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
