package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRenderDiagramReturnsSVG(t *testing.T) {
	request := `{
		"type":"semicircle",
		"seats":8,
		"width":400,
		"rows":2,
		"parties":[
			{"name":"Alpha","abbrev":"A","seats":5,"color":"#cc0000"},
			{"name":"Beta","abbrev":"B","seats":3,"color":"#0000cc"}
		]
	}`
	recorder := httptest.NewRecorder()
	renderDiagram(recorder, httptest.NewRequest(http.MethodPost, "/api/diagrams", strings.NewReader(request)))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if got := recorder.Header().Get("Content-Type"); got != "image/svg+xml; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want SVG", got)
	}
	if body := recorder.Body.String(); !strings.Contains(body, "<svg ") || !strings.Contains(body, "<circle ") {
		t.Fatalf("response does not contain rendered SVG circles: %s", body)
	}
}

func TestRenderDiagramUsesDHondtForSeating(t *testing.T) {
	request := `{
		"type":"semicircle",
		"seatAllocationMethod":"dhondt",
		"seats":10,
		"rows":2,
		"parties":[
			{"name":"Alpha","seats":100,"color":"#ff0000"},
			{"name":"Beta","seats":60,"color":"#0000ff"},
			{"name":"Gamma","seats":30,"color":"#008000"}
		]
	}`
	recorder := httptest.NewRecorder()
	renderDiagram(recorder, httptest.NewRequest(http.MethodPost, "/api/diagrams", strings.NewReader(request)))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	svg := recorder.Body.String()
	for _, expected := range []struct {
		fill  string
		count int
	}{
		{`fill="#ff0000"`, 6},
		{`fill="#0000ff"`, 3},
		{`fill="#008000"`, 1},
	} {
		if got := strings.Count(svg, expected.fill); got != expected.count {
			t.Errorf("%s appears %d times, want %d", expected.fill, got, expected.count)
		}
	}
}

func TestRenderDiagramRejectsUnknownSeatAllocationMethod(t *testing.T) {
	request := `{
		"type":"semicircle",
		"seatAllocationMethod":"imperial",
		"seats":1
	}`
	recorder := httptest.NewRecorder()
	renderDiagram(recorder, httptest.NewRequest(http.MethodPost, "/api/diagrams", strings.NewReader(request)))

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	if !strings.Contains(recorder.Body.String(), "seatAllocationMethod") {
		t.Fatalf("response does not explain the invalid method: %s", recorder.Body.String())
	}
}

func TestRenderDiagramSupportsThreeSemicircleColorMethods(t *testing.T) {
	render := func(seatColorMethod string) *httptest.ResponseRecorder {
		request := `{
			"type":"semicircle",
			"seatColorMethod":"` + seatColorMethod + `",
			"seats":4,
			"rows":2,
			"innerRadius":20,
			"rowSpacing":10,
			"parties":[
				{"name":"Beta","seats":1,"order":2,"color":"#0000cc"},
				{"name":"Alpha","seats":3,"order":1,"color":"#cc0000"}
			]
		}`
		recorder := httptest.NewRecorder()
		renderDiagram(recorder, httptest.NewRequest(http.MethodPost, "/api/diagrams", strings.NewReader(request)))
		return recorder
	}

	sainteLague := render("sainte-lague")
	if sainteLague.Code != http.StatusOK {
		t.Fatalf("Sainte-Laguë status = %d, want %d; body: %s", sainteLague.Code, http.StatusOK, sainteLague.Body.String())
	}
	dhondt := render("dhondt")
	if dhondt.Code != http.StatusOK {
		t.Fatalf("D’Hondt status = %d, want %d; body: %s", dhondt.Code, http.StatusOK, dhondt.Body.String())
	}
	byAngle := render("angle")
	if byAngle.Code != http.StatusOK {
		t.Fatalf("angle-ordered status = %d, want %d; body: %s", byAngle.Code, http.StatusOK, byAngle.Body.String())
	}
	if sainteLague.Body.String() == byAngle.Body.String() {
		t.Fatal("angle-ordered color fill did not change the party seat positions")
	}
	invalid := render("unsupported")
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("invalid color method status = %d, want %d", invalid.Code, http.StatusBadRequest)
	}
}

func TestRenderDiagramRejectsInvalidColor(t *testing.T) {
	request := `{
		"type":"bar",
		"seats":1,
		"parties":[{"name":"Alpha","seats":1,"color":"red"}]
	}`
	recorder := httptest.NewRecorder()
	renderDiagram(recorder, httptest.NewRequest(http.MethodPost, "/api/diagrams", strings.NewReader(request)))

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	if !strings.Contains(recorder.Body.String(), "hex color") {
		t.Fatalf("response does not explain the invalid color: %s", recorder.Body.String())
	}
}

func TestRenderDiagramCanShowCoalitionPartySymbols(t *testing.T) {
	request := `{
		"type":"coalition",
		"seats":2,
		"showPartySymbols":true,
		"partySymbolSize":20,
		"partySymbolFontFamily":"monospace",
		"coalitions":[{"id":1,"name":"Coalition","color":"#006400"}],
		"parties":[{"name":"Alpha","symbol":"A","seats":2,"color":"#cc0000","coalitionId":1}]
	}`
	recorder := httptest.NewRecorder()
	renderDiagram(recorder, httptest.NewRequest(http.MethodPost, "/api/diagrams", strings.NewReader(request)))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), `fill="#ffffff"`) || !strings.Contains(recorder.Body.String(), `font-size="20"`) || !strings.Contains(recorder.Body.String(), `font-family="monospace"`) || !strings.Contains(recorder.Body.String(), ">A</text>") {
		t.Fatalf("response does not contain a white party symbol badge: %s", recorder.Body.String())
	}
}

func TestRenderBarChartCanShowPartySymbolBadges(t *testing.T) {
	request := `{
		"type":"bar",
		"seats":2,
		"width":400,
		"showPartySymbols":true,
		"partySymbolSize":18,
		"partySymbolFontFamily":"serif",
		"parties":[
			{"name":"Alpha","symbol":"A","seats":1,"color":"#cc0000"},
			{"name":"Beta","symbol":"B","seats":1,"color":"#0000cc"}
		]
	}`
	recorder := httptest.NewRecorder()
	renderDiagram(recorder, httptest.NewRequest(http.MethodPost, "/api/diagrams", strings.NewReader(request)))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), `font-size="18"`) || !strings.Contains(recorder.Body.String(), `font-family="serif"`) || !strings.Contains(recorder.Body.String(), ">A</text>") {
		t.Fatalf("response does not contain a sized party-symbol badge: %s", recorder.Body.String())
	}
}

func TestRenderDiagramRejectsUnknownPartySymbolFontFamily(t *testing.T) {
	request := `{
		"type":"bar",
		"seats":1,
		"partySymbolFontFamily":"script",
		"parties":[{"name":"Alpha","symbol":"A","seats":1,"color":"#cc0000"}]
	}`
	recorder := httptest.NewRecorder()
	renderDiagram(recorder, httptest.NewRequest(http.MethodPost, "/api/diagrams", strings.NewReader(request)))

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	if !strings.Contains(recorder.Body.String(), "partySymbolFontFamily") {
		t.Fatalf("response does not explain the invalid font family: %s", recorder.Body.String())
	}
}

func TestRenderDiagramRejectsUnknownFields(t *testing.T) {
	body := `{"type":"bar","seats":1,"unexpected":true}`
	recorder := httptest.NewRecorder()
	renderDiagram(recorder, httptest.NewRequest(http.MethodPost, "/api/diagrams", strings.NewReader(body)))

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestSavedParliamentHandlers(t *testing.T) {
	store, err := newParliamentStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /parliaments/{id}", store.serveParliamentPage)
	mux.HandleFunc("POST /api/parliaments", store.saveHandler)
	mux.HandleFunc("GET /api/parliaments", store.listHandler)
	mux.HandleFunc("GET /api/parliaments/{id}", store.getHandler)

	call := func(method, path, body string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, httptest.NewRequest(method, path, strings.NewReader(body)))
		return recorder
	}
	createdResponse := call(http.MethodPost, "/api/parliaments", `{
		"name":"Annual session",
		"diagram":{"type":"bar","seats":1,"parties":[]}
	}`)
	if createdResponse.Code != http.StatusOK {
		t.Fatalf("create status = %d, want %d; body: %s", createdResponse.Code, http.StatusOK, createdResponse.Body.String())
	}
	var created savedParliament
	if err := json.Unmarshal(createdResponse.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if !validUUID(created.ID) {
		t.Fatalf("generated ID %q is not a UUID", created.ID)
	}
	reopenedStore, err := newParliamentStore(store.directory)
	if err != nil {
		t.Fatal(err)
	}
	persisted, err := reopenedStore.get(created.ID)
	if err != nil || persisted.Name != created.Name {
		t.Fatalf("record was not persisted for a restarted store: record %+v, error %v", persisted, err)
	}

	pageResponse := call(http.MethodGet, "/parliaments/"+created.ID, "")
	if pageResponse.Code != http.StatusOK || !strings.Contains(pageResponse.Body.String(), "Parliament diagram preview") {
		t.Fatalf("UUID URL did not return the app page: status %d; body: %s", pageResponse.Code, pageResponse.Body.String())
	}
	getResponse := call(http.MethodGet, "/api/parliaments/"+created.ID, "")
	var loaded savedParliament
	if getResponse.Code != http.StatusOK {
		t.Fatalf("get status = %d, want %d; body: %s", getResponse.Code, http.StatusOK, getResponse.Body.String())
	}
	if err := json.Unmarshal(getResponse.Body.Bytes(), &loaded); err != nil {
		t.Fatal(err)
	}
	if loaded.Name != created.Name || loaded.Diagram.Type != "bar" {
		t.Fatalf("loaded record = %+v, want the created parliament", loaded)
	}

	updatedResponse := call(http.MethodPost, "/api/parliaments", `{
		"id":"`+created.ID+`",
		"name":"Updated session",
		"diagram":{"type":"semicircle","seats":1,"rows":1,"parties":[]}
	}`)
	if updatedResponse.Code != http.StatusOK {
		t.Fatalf("update status = %d, want %d; body: %s", updatedResponse.Code, http.StatusOK, updatedResponse.Body.String())
	}
	var updated savedParliament
	if err := json.Unmarshal(updatedResponse.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if updated.ID != created.ID || updated.Name != "Updated session" || !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("updated record = %+v, want same ID and creation time with the new name", updated)
	}

	listResponse := call(http.MethodGet, "/api/parliaments", "")
	var records []savedParliamentSummary
	if listResponse.Code != http.StatusOK {
		t.Fatalf("list status = %d, want %d; body: %s", listResponse.Code, http.StatusOK, listResponse.Body.String())
	}
	if err := json.Unmarshal(listResponse.Body.Bytes(), &records); err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].Name != "Updated session" {
		t.Fatalf("listed records = %+v, want one updated record", records)
	}
}

func TestServeIndex(t *testing.T) {
	recorder := httptest.NewRecorder()
	serveIndex(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if !strings.Contains(recorder.Body.String(), "Parliament diagram preview") {
		t.Fatal("index response does not contain the preview interface")
	}
	for _, diagram := range []string{"semicircle", "bar", "rectangular", "coalition"} {
		if !strings.Contains(recorder.Body.String(), `data-diagram-options="`+diagram+`"`) {
			t.Errorf("index response does not contain a separate %s settings group", diagram)
		}
	}
	for _, option := range []string{"rowSpacing", "maxHeight", "barWidthRatio", "spacing", "coalitionGap", "hideCoalitionBackground", "partySymbolSize", "partySymbolFontFamily"} {
		if !strings.Contains(recorder.Body.String(), `data-option="`+option+`"`) {
			t.Errorf("index response does not contain the %s diagram option", option)
		}
	}
	if !strings.Contains(recorder.Body.String(), "readActiveDiagramOptions") {
		t.Error("index response does not submit settings from the active diagram group")
	}
}
