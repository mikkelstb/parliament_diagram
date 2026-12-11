package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"io"
	"log/slog"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	parliament "github.com/mikkelstb/parliament_diagram"
)

const (
	maxRequestBytes = 1 << 20
	maxSeats        = 5000
	maxParties      = 100
	maxCoalitions   = 50
	maxCanvasWidth  = 2000
	maxLabelLength  = 100
)

//go:embed index.html
var webFiles embed.FS

type renderRequest struct {
	Type                    string           `json:"type"`
	Seats                   int              `json:"seats"`
	Width                   int              `json:"width"`
	ShowCoalitions          bool             `json:"showCoalitions"`
	SeatAllocationMethod    string           `json:"seatAllocationMethod"`
	SeatColorMethod         string           `json:"seatColorMethod"`
	Rows                    int              `json:"rows"`
	SeatsPerRow             int              `json:"seatsPerRow"`
	SeatRadius              float64          `json:"seatRadius"`
	Spacing                 float64          `json:"spacing"`
	InnerRadius             float64          `json:"innerRadius"`
	RowSpacing              float64          `json:"rowSpacing"`
	AngleDegrees            float64          `json:"angleDegrees"`
	SeatColorOrder          string           `json:"seatColorOrder,omitempty"`
	MaxHeight               float64          `json:"maxHeight"`
	Padding                 float64          `json:"padding"`
	LabelHeight             float64          `json:"labelHeight"`
	BarWidthRatio           float64          `json:"barWidthRatio"`
	CoalitionGap            float64          `json:"coalitionGap"`
	HeaderHeight            float64          `json:"headerHeight"`
	HideCoalitionBackground bool             `json:"hideCoalitionBackground"`
	ShowPartySymbols        bool             `json:"showPartySymbols"`
	PartySymbolSize         float64          `json:"partySymbolSize"`
	PartySymbolFontFamily   string           `json:"partySymbolFontFamily"`
	Parties                 []partyInput     `json:"parties"`
	Coalitions              []coalitionInput `json:"coalitions"`
}

type partyInput struct {
	Name        string `json:"name"`
	Symbol      string `json:"symbol"`
	Abbrev      string `json:"abbrev"`
	Order       int    `json:"order"`
	Seats       int    `json:"seats"`
	Color       string `json:"color"`
	CoalitionID int    `json:"coalitionId"`
}

type coalitionInput struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Order int    `json:"order"`
	Color string `json:"color"`
}

type savedParliament struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	CreatedAt time.Time     `json:"createdAt"`
	UpdatedAt time.Time     `json:"updatedAt"`
	Diagram   renderRequest `json:"diagram"`
}

type savedParliamentSummary struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type saveParliamentRequest struct {
	ID      string        `json:"id"`
	Name    string        `json:"name"`
	Diagram renderRequest `json:"diagram"`
}

type parliamentStore struct {
	directory string
	mu        sync.RWMutex
}

var (
	errInvalidParliamentID     = errors.New("id must be a UUID")
	errInvalidParliamentName   = errors.New("invalid parliament name")
	errSavedParliamentNotFound = errors.New("saved parliament not found")
)

func newParliamentStore(directory string) (*parliamentStore, error) {
	if err := os.MkdirAll(directory, 0700); err != nil {
		return nil, fmt.Errorf("create parliament data directory: %w", err)
	}
	return &parliamentStore{directory: directory}, nil
}

func (store *parliamentStore) save(name, id string, diagram renderRequest) (savedParliament, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > maxLabelLength {
		return savedParliament{}, fmt.Errorf("%w: must be between 1 and %d characters", errInvalidParliamentName, maxLabelLength)
	}

	store.mu.Lock()
	defer store.mu.Unlock()

	now := time.Now().UTC()
	record := savedParliament{
		Name:      name,
		UpdatedAt: now,
		Diagram:   diagram,
	}
	if id != "" {
		if !validUUID(id) {
			return savedParliament{}, errInvalidParliamentID
		}
		id = strings.ToLower(id)
		existing, err := store.read(id)
		if err != nil {
			return savedParliament{}, err
		}
		record.ID = id
		record.CreatedAt = existing.CreatedAt
	} else {
		for attempt := 0; attempt < 5; attempt++ {
			generatedID, err := newUUID()
			if err != nil {
				return savedParliament{}, fmt.Errorf("generate parliament ID: %w", err)
			}
			_, err = os.Stat(filepath.Join(store.directory, generatedID+".json"))
			if errors.Is(err, os.ErrNotExist) {
				record.ID = generatedID
				break
			}
			if err != nil {
				return savedParliament{}, fmt.Errorf("check generated parliament ID: %w", err)
			}
		}
		if record.ID == "" {
			return savedParliament{}, errors.New("could not generate a unique parliament ID")
		}
		record.CreatedAt = now
	}

	if err := store.write(record); err != nil {
		return savedParliament{}, err
	}
	return record, nil
}

func (store *parliamentStore) get(id string) (savedParliament, error) {
	if !validUUID(id) {
		return savedParliament{}, errSavedParliamentNotFound
	}
	store.mu.RLock()
	defer store.mu.RUnlock()
	return store.read(strings.ToLower(id))
}

func (store *parliamentStore) list() ([]savedParliamentSummary, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()

	files, err := os.ReadDir(store.directory)
	if err != nil {
		return nil, fmt.Errorf("read parliament data directory: %w", err)
	}
	records := make([]savedParliamentSummary, 0, len(files))
	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".json" {
			continue
		}
		id := strings.TrimSuffix(file.Name(), ".json")
		if !validUUID(id) {
			return nil, fmt.Errorf("invalid parliament filename %q", file.Name())
		}
		record, err := store.read(id)
		if err != nil {
			return nil, err
		}
		records = append(records, savedParliamentSummary{
			ID:        record.ID,
			Name:      record.Name,
			CreatedAt: record.CreatedAt,
			UpdatedAt: record.UpdatedAt,
		})
	}
	sort.Slice(records, func(i, j int) bool {
		if records[i].UpdatedAt.Equal(records[j].UpdatedAt) {
			return records[i].Name < records[j].Name
		}
		return records[i].UpdatedAt.After(records[j].UpdatedAt)
	})
	return records, nil
}

func (store *parliamentStore) read(id string) (savedParliament, error) {
	data, err := os.ReadFile(filepath.Join(store.directory, id+".json"))
	if errors.Is(err, os.ErrNotExist) {
		return savedParliament{}, errSavedParliamentNotFound
	}
	if err != nil {
		return savedParliament{}, fmt.Errorf("read saved parliament %s: %w", id, err)
	}
	var record savedParliament
	if err := json.Unmarshal(data, &record); err != nil {
		return savedParliament{}, fmt.Errorf("decode saved parliament %s: %w", id, err)
	}
	if record.ID != id || strings.TrimSpace(record.Name) == "" {
		return savedParliament{}, fmt.Errorf("saved parliament %s has invalid metadata", id)
	}
	return record, nil
}

func (store *parliamentStore) write(record savedParliament) error {
	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return fmt.Errorf("encode saved parliament: %w", err)
	}
	file, err := os.CreateTemp(store.directory, ".parliament-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary parliament file: %w", err)
	}
	tempName := file.Name()
	defer os.Remove(tempName)

	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return fmt.Errorf("write saved parliament: %w", err)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return fmt.Errorf("sync saved parliament: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close saved parliament: %w", err)
	}
	if err := os.Rename(tempName, filepath.Join(store.directory, record.ID+".json")); err != nil {
		return fmt.Errorf("store saved parliament: %w", err)
	}
	return nil
}

func newUUID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(value[:])
	return encoded[:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:], nil
}

func validUUID(value string) bool {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' {
		return false
	}
	for i, char := range value {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			continue
		}
		if !(char >= '0' && char <= '9' || char >= 'a' && char <= 'f' || char >= 'A' && char <= 'F') {
			return false
		}
	}
	return true
}

func main() {
	dataDirectory := os.Getenv("PARLIAMENT_DATA_DIR")
	if dataDirectory == "" {
		dataDirectory = filepath.Join("data", "parliaments")
	}
	store, err := newParliamentStore(dataDirectory)
	if err != nil {
		slog.Error("parliament storage unavailable", "error", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", serveIndex)
	mux.HandleFunc("GET /parliaments/{id}", store.serveParliamentPage)
	mux.HandleFunc("POST /api/diagrams", renderDiagram)
	mux.HandleFunc("POST /api/parliaments", store.saveHandler)
	mux.HandleFunc("GET /api/parliaments", store.listHandler)
	mux.HandleFunc("GET /api/parliaments/{id}", store.getHandler)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	address := os.Getenv("ADDR")
	if address == "" {
		address = "127.0.0.1:8080"
	}
	server := &http.Server{
		Addr:              address,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	slog.Info("diagram web service listening", "address", address)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("web service stopped", "error", err)
		os.Exit(1)
	}
}

func (store *parliamentStore) serveParliamentPage(w http.ResponseWriter, r *http.Request) {
	if !validUUID(r.PathValue("id")) {
		http.NotFound(w, r)
		return
	}
	serveIndex(w, r)
}

func (store *parliamentStore) saveHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request saveParliamentRequest
	if err := decoder.Decode(&request); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid JSON request: "+err.Error())
		return
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		writeJSONError(w, http.StatusBadRequest, "request must contain exactly one JSON value")
		return
	}
	if _, err := request.Diagram.buildDiagram(); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	record, err := store.save(request.Name, request.ID, request.Diagram)
	if err != nil {
		if errors.Is(err, errSavedParliamentNotFound) {
			writeJSONError(w, http.StatusNotFound, "saved parliament not found")
			return
		}
		if errors.Is(err, errInvalidParliamentID) || errors.Is(err, errInvalidParliamentName) {
			writeJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
		slog.Error("could not save parliament", "error", err)
		writeJSONError(w, http.StatusInternalServerError, "could not save parliament")
		return
	}
	writeJSON(w, http.StatusOK, record)
}

func (store *parliamentStore) listHandler(w http.ResponseWriter, _ *http.Request) {
	records, err := store.list()
	if err != nil {
		slog.Error("could not list saved parliaments", "error", err)
		writeJSONError(w, http.StatusInternalServerError, "could not list saved parliaments")
		return
	}
	writeJSON(w, http.StatusOK, records)
}

func (store *parliamentStore) getHandler(w http.ResponseWriter, r *http.Request) {
	record, err := store.get(r.PathValue("id"))
	if errors.Is(err, errSavedParliamentNotFound) {
		writeJSONError(w, http.StatusNotFound, "saved parliament not found")
		return
	}
	if err != nil {
		slog.Error("could not read saved parliament", "error", err)
		writeJSONError(w, http.StatusInternalServerError, "could not read saved parliament")
		return
	}
	writeJSON(w, http.StatusOK, record)
}

func serveIndex(w http.ResponseWriter, _ *http.Request) {
	index, err := webFiles.ReadFile("index.html")
	if err != nil {
		http.Error(w, "web interface is unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(index)
}

func renderDiagram(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var request renderRequest
	if err := decoder.Decode(&request); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid JSON request: "+err.Error())
		return
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		writeJSONError(w, http.StatusBadRequest, "request must contain exactly one JSON value")
		return
	}

	diagram, err := request.buildDiagram()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	reader, err := diagram.AsReader()
	if err != nil {
		slog.Error("diagram render failed", "error", err)
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	svg, err := io.ReadAll(reader)
	if err != nil {
		slog.Error("diagram output could not be read", "error", err)
		writeJSONError(w, http.StatusInternalServerError, "could not read rendered diagram")
		return
	}

	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(svg)
}

func (request renderRequest) buildDiagram() (parliament.Diagram, error) {
	switch request.SeatAllocationMethod {
	case "", string(parliament.SeatAllocationSainteLague), string(parliament.SeatAllocationDHondt):
	default:
		return nil, fmt.Errorf("seatAllocationMethod must be one of: sainte-lague, dhondt")
	}
	switch request.SeatColorMethod {
	case "", string(parliament.SemicircleSeatColorMethodSainteLague), string(parliament.SemicircleSeatColorMethodDHondt), string(parliament.SemicircleSeatColorMethodByAngle):
	default:
		return nil, fmt.Errorf("seatColorMethod must be one of: sainte-lague, dhondt, angle")
	}
	switch request.SeatColorOrder {
	case "", "row", "angle":
	default:
		return nil, fmt.Errorf("seatColorOrder must be one of: row, angle")
	}
	seatColorMethod := request.SeatColorMethod
	if request.Type == "semicircle" && seatColorMethod == "" {
		switch request.SeatColorOrder {
		case "angle":
			seatColorMethod = string(parliament.SemicircleSeatColorMethodByAngle)
		case "row", "":
			if request.SeatAllocationMethod == string(parliament.SeatAllocationDHondt) {
				seatColorMethod = string(parliament.SemicircleSeatColorMethodDHondt)
			} else {
				seatColorMethod = string(parliament.SemicircleSeatColorMethodSainteLague)
			}
		}
	}
	if request.Type != "semicircle" && (request.SeatColorMethod != "" || request.SeatColorOrder != "") {
		return nil, fmt.Errorf("seatColorMethod is only supported for semicircle diagrams")
	}
	if request.Seats < 0 || request.Seats > maxSeats {
		return nil, fmt.Errorf("seats must be between 0 and %d", maxSeats)
	}
	if request.Width < 0 || request.Width > maxCanvasWidth {
		return nil, fmt.Errorf("width must be between 0 and %d pixels", maxCanvasWidth)
	}
	if len(request.Parties) > maxParties {
		return nil, fmt.Errorf("at most %d parties are allowed", maxParties)
	}
	if len(request.Coalitions) > maxCoalitions {
		return nil, fmt.Errorf("at most %d coalitions are allowed", maxCoalitions)
	}
	if request.Rows < 0 || request.Rows > maxSeats {
		return nil, fmt.Errorf("rows must be between 0 and %d", maxSeats)
	}
	if request.SeatsPerRow < 0 || request.SeatsPerRow > maxSeats {
		return nil, fmt.Errorf("seatsPerRow must be between 0 and %d", maxSeats)
	}
	for _, field := range []struct {
		name  string
		value float64
	}{
		{"seatRadius", request.SeatRadius},
		{"spacing", request.Spacing},
		{"innerRadius", request.InnerRadius},
		{"rowSpacing", request.RowSpacing},
		{"maxHeight", request.MaxHeight},
		{"padding", request.Padding},
		{"labelHeight", request.LabelHeight},
		{"coalitionGap", request.CoalitionGap},
		{"headerHeight", request.HeaderHeight},
	} {
		if !finite(field.value) || field.value < 0 || field.value > 1000 {
			return nil, fmt.Errorf("%s must be between 0 and 1000", field.name)
		}
	}
	if !finite(request.AngleDegrees) || request.AngleDegrees < 0 || request.AngleDegrees > 360 {
		return nil, fmt.Errorf("angleDegrees must be between 0 and 360")
	}
	if !finite(request.BarWidthRatio) || request.BarWidthRatio < 0 || request.BarWidthRatio > 1 {
		return nil, fmt.Errorf("barWidthRatio must be between 0 and 1")
	}
	if !finite(request.PartySymbolSize) || (request.PartySymbolSize != 0 && (request.PartySymbolSize < 8 || request.PartySymbolSize > 64)) {
		return nil, fmt.Errorf("partySymbolSize must be 0 (default) or between 8 and 64")
	}
	switch request.PartySymbolFontFamily {
	case "", "sans-serif", "serif", "monospace":
	default:
		return nil, fmt.Errorf("partySymbolFontFamily must be one of: sans-serif, serif, monospace")
	}

	data := parliament.NewParliament(request.Seats)
	coalitionIDs := make(map[int]struct{}, len(request.Coalitions))
	for i, input := range request.Coalitions {
		if input.ID <= 0 {
			return nil, fmt.Errorf("coalition %d must have an ID greater than 0", i+1)
		}
		if _, exists := coalitionIDs[input.ID]; exists {
			return nil, fmt.Errorf("coalition ID %d is duplicated", input.ID)
		}
		if err := validateLabel("coalition name", input.Name); err != nil {
			return nil, fmt.Errorf("coalition %d: %w", i+1, err)
		}
		coalitionColor, err := parseColor(input.Color)
		if err != nil {
			return nil, fmt.Errorf("coalition %d color: %w", i+1, err)
		}
		coalitionIDs[input.ID] = struct{}{}
		data.AddCoalition(parliament.Coalition{
			ID:    parliament.CoalitionID(input.ID),
			Name:  input.Name,
			Order: input.Order,
			Color: coalitionColor,
		})
	}

	for i, input := range request.Parties {
		if input.Seats < 0 || input.Seats > maxSeats {
			return nil, fmt.Errorf("party %d seats must be between 0 and %d", i+1, maxSeats)
		}
		if err := validateLabel("name", input.Name); err != nil {
			return nil, fmt.Errorf("party %d: %w", i+1, err)
		}
		if err := validateLabel("symbol", input.Symbol); err != nil {
			return nil, fmt.Errorf("party %d: %w", i+1, err)
		}
		if err := validateLabel("abbreviation", input.Abbrev); err != nil {
			return nil, fmt.Errorf("party %d: %w", i+1, err)
		}
		if input.CoalitionID != 0 {
			if _, exists := coalitionIDs[input.CoalitionID]; !exists {
				return nil, fmt.Errorf("party %d references unknown coalition ID %d", i+1, input.CoalitionID)
			}
		}
		partyColor, err := parseColor(input.Color)
		if err != nil {
			return nil, fmt.Errorf("party %d color: %w", i+1, err)
		}
		data.AddParty(parliament.Party{
			Name:        input.Name,
			Symbol:      input.Symbol,
			Abbrev:      input.Abbrev,
			Order:       input.Order,
			Seats:       input.Seats,
			Color:       partyColor,
			CoalitionID: parliament.CoalitionID(input.CoalitionID),
		})
	}

	options := parliament.DiagramOptions{
		Width:                request.Width,
		Renderer:             parliament.NewSVGRenderer(),
		ShowCoalitions:       request.ShowCoalitions,
		SeatAllocationMethod: parliament.SeatAllocationMethod(request.SeatAllocationMethod),
	}
	switch request.Type {
	case "semicircle":
		rows := request.Rows
		if rows == 0 {
			rows = 8
		}
		seatRadius := request.SeatRadius
		if seatRadius == 0 {
			seatRadius = 8
		}
		return parliament.NewSemicircleDiagram(data, parliament.SemicircleOptions{
			DiagramOptions:  options,
			Rows:            rows,
			InnerRadius:     request.InnerRadius,
			SeatRadius:      seatRadius,
			RowSpacing:      request.RowSpacing,
			AngleDegrees:    request.AngleDegrees,
			SeatColorMethod: parliament.SemicircleSeatColorMethod(seatColorMethod),
		}), nil
	case "bar":
		return parliament.NewBarChartDiagram(data, parliament.BarChartOptions{
			DiagramOptions:        options,
			MaxHeight:             request.MaxHeight,
			Padding:               request.Padding,
			LabelHeight:           request.LabelHeight,
			BarWidthRatio:         request.BarWidthRatio,
			ShowPartySymbols:      request.ShowPartySymbols,
			PartySymbolSize:       request.PartySymbolSize,
			PartySymbolFontFamily: request.PartySymbolFontFamily,
		}), nil
	case "rectangular":
		return parliament.NewRectangularSeatingDiagram(data, parliament.RectangularSeatingOptions{
			DiagramOptions: options,
			Rows:           request.Rows,
			SeatRadius:     request.SeatRadius,
			Spacing:        request.Spacing,
		}), nil
	case "coalition":
		return parliament.NewCoalitionSeatingDiagram(data, parliament.CoalitionSeatingOptions{
			DiagramOptions:          options,
			Rows:                    request.Rows,
			SeatsPerRow:             request.SeatsPerRow,
			SeatRadius:              request.SeatRadius,
			Spacing:                 request.Spacing,
			CoalitionGap:            request.CoalitionGap,
			HeaderHeight:            request.HeaderHeight,
			HideCoalitionBackground: request.HideCoalitionBackground,
			ShowPartySymbols:        request.ShowPartySymbols,
			PartySymbolSize:         request.PartySymbolSize,
			PartySymbolFontFamily:   request.PartySymbolFontFamily,
		}), nil
	default:
		return nil, fmt.Errorf("type must be one of: semicircle, bar, rectangular, coalition")
	}
}

func validateLabel(name, value string) error {
	if len(value) > maxLabelLength {
		return fmt.Errorf("%s must be at most %d characters", name, maxLabelLength)
	}
	return nil
}

func parseColor(value string) (color.Color, error) {
	if value == "" {
		return nil, nil
	}
	if len(value) != 7 || value[0] != '#' {
		return nil, fmt.Errorf("must be a hex color such as #336699")
	}
	rgb, err := strconv.ParseUint(strings.TrimPrefix(value, "#"), 16, 24)
	if err != nil {
		return nil, fmt.Errorf("must be a hex color such as #336699")
	}
	return color.NRGBA{
		R: uint8(rgb >> 16),
		G: uint8(rgb >> 8),
		B: uint8(rgb),
		A: 255,
	}, nil
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Error("could not write JSON response", "error", err)
	}
}
