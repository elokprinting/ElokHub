package app
	
import (
	"archive/zip"
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	
	"strings"
	"testing"

	"elokhub/backend/internal/config"
	"elokhub/backend/internal/database"
	"elokhub/backend/internal/realtime"

	"github.com/gofiber/fiber/v2"
)

func setupTestApp(t *testing.T) (*fiber.App, func()) {
	t.Helper()
	tmpDir := t.TempDir()
	cfg := &config.Config{
		Port:              "0",
		FrontendOrigin:    "http://localhost:5173",
		CommitteePasscode: "ELOK2027",
		JWTSecret:         "test-secret-32-bytes-minimum-len-ok",
		DBPath:            filepath.Join(tmpDir, "test.db"),
		UploadDir:         filepath.Join(tmpDir, "photos"),
		MaterialsDir:      filepath.Join(tmpDir, "materials"),
	}
	db, err := database.ConnectAndMigrate(cfg.DBPath)
	if err != nil {
		t.Fatalf("db init: %v", err)
	}
	if err := database.SeedInitialData(db); err != nil {
		t.Fatalf("seed: %v", err)
	}
	hub := realtime.NewHub()
	fiberApp := NewFiberApp(db, cfg, hub)
	return fiberApp, func() { _ = db.Close() }
}

func doJSONReq(t *testing.T, fiberApp *fiber.App, method, url, bearer string, body interface{}) (int, map[string]interface{}) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, url, reader)
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := fiberApp.Test(req, -1)
	if err != nil {
		t.Fatalf("%s %s failed: %v", method, url, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out map[string]interface{}
	_ = json.Unmarshal(raw, &out)
	return resp.StatusCode, out
}

func TestElokHubCoreFlowsAndSecurity(t *testing.T) {
	fiberApp, cleanup := setupTestApp(t)
	defer cleanup()

	// 1. Admin route must reject unauthenticated requests
	code, _ := doJSONReq(t, fiberApp, "GET", "/api/admin/dashboard", "", nil)
	if code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauth admin dashboard, got %d", code)
	}

	// 2. Public Event Info: venue masked by default & spoiler items hidden
	code, info := doJSONReq(t, fiberApp, "GET", "/api/public/event-info", "", nil)
	if code != http.StatusOK {
		t.Fatalf("event-info status=%d", code)
	}
	infoData := info["data"].(map[string]interface{})
	if infoData["venue_name"] != "Hotel Bintang 4 Jambi" {
		t.Errorf("expected masked venue 'Hotel Bintang 4 Jambi', got %v", infoData["venue_name"])
	}
	rundownBytes, _ := json.Marshal(infoData["rundown"])
	if strings.Contains(strings.ToLower(string(rundownBytes)), "bonus tahunan") {
		t.Errorf("spoiler item 'Bonus Tahunan' leaked in public rundown!")
	}

	// 3. Lookup Participants must NOT leak qr_token or room_number
	code, lookup := doJSONReq(t, fiberApp, "GET", "/api/public/participants/lookup?q=Yusuf", "", nil)
	if code != http.StatusOK {
		t.Fatalf("lookup status=%d", code)
	}
	items := lookup["data"].([]interface{})
	if len(items) == 0 {
		t.Fatalf("expected Yusuf in lookup")
	}
	yusuf := items[0].(map[string]interface{})
	if _, leaked := yusuf["qr_token"]; leaked {
		t.Fatalf("qr_token leaked in public lookup!")
	}
	yusufID := int64(yusuf["id"].(float64))

	// 3b. Pendamping/Keluarga must be excluded from public /checkin lookup
	code, pendLookup := doJSONReq(t, fiberApp, "GET", "/api/public/participants/lookup?q=Meiza", "", nil)
	if code != http.StatusOK {
		t.Fatalf("pendamping lookup status=%d", code)
	}
	if pendItems := pendLookup["data"].([]interface{}); len(pendItems) != 0 {
		t.Fatalf("expected PENDAMPING to be excluded from public checkin lookup, got %d items", len(pendItems))
	}

	// 4. Dynamic-QR Self Check-In + Room Reveal Lock (must hide room before 17.00)
	checkinCode := testCheckinCode(t, fiberApp)
	code, checkin := doJSONReq(t, fiberApp, "POST", "/api/public/checkin/self", "", map[string]interface{}{
		"participant_id": yusufID,
		"checkin_code":   checkinCode,
	})
	if code != http.StatusOK {
		t.Fatalf("self checkin status=%d", code)
	}
	pass := checkin["data"].(map[string]interface{})
	if pass["morning_checked_in"] != true || pass["show_gajihub_reminder"] != true {
		t.Errorf("expected morning_checked_in=true and show_gajihub_reminder=true for TIM_ELOK")
	}
	if pass["room_number"] != nil {
		t.Errorf("Room Reveal Lock violated! room_number=%v before unlock", pass["room_number"])
	}
	yusufToken := pass["qr_token"].(string)

	// 4b. Claiming an already-registered name from the list must be rejected (409)
	code, _ = doJSONReq(t, fiberApp, "POST", "/api/public/checkin/self", "", map[string]interface{}{
		"participant_id": yusufID,
		"checkin_code":   checkinCode,
	})
	if code != http.StatusConflict {
		t.Errorf("expected 409 when claiming a device-bound name, got %d", code)
	}

	// 5. Admin Login with shared passcode
	code, loginResp := doJSONReq(t, fiberApp, "POST", "/api/admin/login", "", map[string]string{"passcode": "ELOK2027"})
	if code != http.StatusOK {
		t.Fatalf("admin login status=%d", code)
	}
	adminJWT := loginResp["data"].(map[string]interface{})["token"].(string)

	// 5b. Admin closes QR check-in -> self check-in must return 403
	code, _ = doJSONReq(t, fiberApp, "PUT", "/api/admin/settings", adminJWT, map[string]string{
		"checkin_enabled": "false",
	})
	if code != http.StatusOK {
		t.Fatalf("close checkin status=%d", code)
	}
	code, _ = doJSONReq(t, fiberApp, "POST", "/api/public/checkin/self", "", map[string]interface{}{
		"qr_token":     yusufToken,
		"checkin_code": checkinCode,
	})
	if code != http.StatusForbidden {
		t.Errorf("expected 403 when checkin_enabled=false, got %d", code)
	}
	// Re-open QR check-in
	_, _ = doJSONReq(t, fiberApp, "PUT", "/api/admin/settings", adminJWT, map[string]string{
		"checkin_enabled": "true",
	})

	// 6. Unlock rooms & reveal venue via Admin Settings
	code, _ = doJSONReq(t, fiberApp, "PUT", "/api/admin/settings", adminJWT, map[string]string{
		"room_reveal_enabled": "true",
		"reveal_venue_name":   "true",
	})
	if code != http.StatusOK {
		t.Fatalf("update settings status=%d", code)
	}

	// Verify room & roommates now appear on Yusuf's pass
	code, unlockedPass := doJSONReq(t, fiberApp, "GET", "/api/public/pass/"+yusufToken, "", nil)
	if code != http.StatusOK {
		t.Fatalf("get pass status=%d", code)
	}
	upData := unlockedPass["data"].(map[string]interface{})
	if upData["room_number"] != "01" || upData["bed_type"] != "Single Bed" {
		t.Errorf("expected room 01 Single Bed after unlock, got %v / %v", upData["room_number"], upData["bed_type"])
	}

	// 6b. Verify all Admin List endpoints return 200 OK
	for _, ep := range []struct {
		path   string
		minLen int
	}{
		{"/api/admin/participants", 36},
		{"/api/admin/rundown", 40},
		{"/api/admin/rooms", 17},
		{"/api/admin/quiz/questions", 3},
	} {
		code, resp := doJSONReq(t, fiberApp, "GET", ep.path, adminJWT, nil)
		if code != http.StatusOK {
			t.Fatalf("%s status=%d", ep.path, code)
		}
		arr := resp["data"].([]interface{})
		if len(arr) < ep.minLen {
			t.Errorf("%s expected >= %d items, got %d", ep.path, ep.minLen, len(arr))
		}
		if ep.path == "/api/admin/participants" {
			var pendID int64
			for _, raw := range arr {
				pm := raw.(map[string]interface{})
				if pm["participant_type"] == "PENDAMPING" {
					pendID = int64(pm["id"].(float64))
					break
				}
			}
			if pendID == 0 {
				t.Fatalf("expected a seeded PENDAMPING participant in admin list")
			}
			code, _ = doJSONReq(t, fiberApp, "POST", "/api/public/checkin/self", "", map[string]interface{}{
				"participant_id": pendID,
				"checkin_code":   checkinCode,
			})
			if code != http.StatusForbidden {
				t.Errorf("expected 403 when PENDAMPING attempts self check-in, got %d", code)
			}
		}
	}
	code, _ = doJSONReq(t, fiberApp, "GET", "/api/admin/dashboard", adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("admin dashboard status=%d", code)
	}

	// 7. Live Quiz: open question, verify correct_option hidden, submit answer, reject duplicate
	code, _ = doJSONReq(t, fiberApp, "POST", "/api/admin/quiz/control", adminJWT, map[string]interface{}{
		"action":      "open_question",
		"question_id": 1,
	})
	if code != http.StatusOK {
		t.Fatalf("open_question status=%d", code)
	}
	code, qState := doJSONReq(t, fiberApp, "GET", "/api/public/quiz/state?qr_token="+yusufToken, "", nil)
	if code != http.StatusOK {
		t.Fatalf("quiz state status=%d", code)
	}
	activeQ := qState["data"].(map[string]interface{})["active_question"].(map[string]interface{})
	if _, leaked := activeQ["correct_option"]; leaked {
		t.Fatalf("correct_option leaked while QUESTION_OPEN!")
	}
	code, _ = doJSONReq(t, fiberApp, "POST", "/api/public/quiz/answer", "", map[string]interface{}{
		"qr_token":        yusufToken,
		"question_id":     1,
		"selected_option": "B",
	})
	if code != http.StatusOK {
		t.Fatalf("submit quiz answer status=%d", code)
	}
	code, _ = doJSONReq(t, fiberApp, "POST", "/api/public/quiz/answer", "", map[string]interface{}{
		"qr_token":        yusufToken,
		"question_id":     1,
		"selected_option": "A",
	})
	if code != http.StatusConflict {
		t.Errorf("expected 409 on duplicate quiz answer, got %d", code)
	}

	// 8. Instan Photo Upload rejects fake HTML disguised as .jpg
	var fakeBuf bytes.Buffer
	mw := multipart.NewWriter(&fakeBuf)
	_ = mw.WriteField("qr_token", yusufToken)
	fw, _ := mw.CreateFormFile("photo", "evil.jpg")
	_, _ = fw.Write([]byte("<html><script>alert(1)</script></html>"))
	_ = mw.Close()

	reqEvil := httptest.NewRequest("POST", "/api/public/photos/instan", &fakeBuf)
	reqEvil.Header.Set("Content-Type", mw.FormDataContentType())
	respEvil, err := fiberApp.Test(reqEvil, -1)
	if err != nil {
		t.Fatalf("evil upload test failed: %v", err)
	}
	if respEvil.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 rejecting fake image magic bytes, got %d", respEvil.StatusCode)
	}

	// 9. Materials Upload (Admin uploads PPTX/PDF/Video & Link -> visible in public materials)
	var matBuf bytes.Buffer
	mmw := multipart.NewWriter(&matBuf)
	_ = mmw.WriteField("title", "Slide Evaluasi 2026")
	_ = mmw.WriteField("category", "Materi Paparan")
	_ = mmw.WriteField("is_public", "true")
	mfw, _ := mmw.CreateFormFile("file", "evaluasi_2026.pdf")
	_, _ = mfw.Write([]byte("%PDF-1.4 sample content"))
	_ = mmw.Close()

	reqMat := httptest.NewRequest("POST", "/api/admin/materials", &matBuf)
	reqMat.Header.Set("Content-Type", mmw.FormDataContentType())
	reqMat.Header.Set("Authorization", "Bearer "+adminJWT)
	respMat, err := fiberApp.Test(reqMat, -1)
	if err != nil || respMat.StatusCode != http.StatusOK {
		t.Fatalf("admin material upload failed: err=%v status=%d", err, respMat.StatusCode)
	}

	code, pubMats := doJSONReq(t, fiberApp, "GET", "/api/public/materials", "", nil)
	if code != http.StatusOK {
		t.Fatalf("public materials status=%d", code)
	}
	matList := pubMats["data"].([]interface{})
	if len(matList) != 1 {
		t.Errorf("expected 1 public material, got %d", len(matList))
	}

	// 10. Unified Stage Projector Control
	code, stResp := doJSONReq(t, fiberApp, "POST", "/api/admin/stage/control", adminJWT, map[string]interface{}{
		"mode":        "LAUNCHING",
		"launch_step": 3,
	})
	if code != http.StatusOK {
		t.Fatalf("stage control status=%d", code)
	}
	stData := stResp["data"].(map[string]interface{})
	if stData["mode"] != "LAUNCHING" || int(stData["launch_step"].(float64)) != 3 {
		t.Errorf("unexpected stage state: %v", stData)
	}
	code, pubSt := doJSONReq(t, fiberApp, "GET", "/api/public/stage", "", nil)
	if code != http.StatusOK {
		t.Fatalf("public stage status=%d", code)
	}
	if pubSt["data"].(map[string]interface{})["total_pax"].(float64) < 36 {
		t.Errorf("expected >= 36 total_pax in stage state")
	}

	// 11. PPTX Import -> Stage Projection (notes omitted from public stage) -> Slide Edit -> Delete
	var pptBuf bytes.Buffer
	pzw := zip.NewWriter(&pptBuf)
	for name, content := range map[string]string{
		"ppt/presentation.xml": `<p:presentation xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><p:sldIdLst><p:sldId id="256" r:id="rId1"/></p:sldIdLst></p:presentation>`,
		"ppt/_rels/presentation.xml.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/slide" Target="slides/slide1.xml"/></Relationships>`,
		"ppt/slides/slide1.xml": `<p:sld xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main"><p:cSld><p:spTree><p:sp><p:nvSpPr><p:cNvPr id="2" name="T"/><p:nvPr><p:ph type="title"/></p:nvPr></p:nvSpPr><p:txBody><a:p><a:r><a:rPr sz="4000"/><a:t>Paparan Strategi 2027</a:t></a:r></a:p></p:txBody></p:sp><p:sp><p:nvSpPr><p:cNvPr id="3" name="B"/><p:nvPr/></p:nvSpPr><p:spPr><a:xfrm><a:off x="0" y="2000000"/></a:xfrm></p:spPr><p:txBody><a:p><a:r><a:rPr sz="1800"/><a:t>Target Ekspansi Nasional</a:t></a:r></a:p></p:txBody></p:sp></p:spTree></p:cSld></p:sld>`,
		"ppt/slides/_rels/slide1.xml.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/notesSlide" Target="../notesSlides/notesSlide1.xml"/></Relationships>`,
		"ppt/notesSlides/notesSlide1.xml": `<p:notes xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main"><p:cSld><p:spTree><p:sp><p:nvSpPr><p:cNvPr id="2" name="N"/><p:nvPr/></p:nvPr><p:txBody><a:p><a:r><a:t>Rahasia speaker notes operator</a:t></a:r></a:p></p:txBody></p:sp></p:spTree></p:cSld></p:notes>`,
	} {
		w, _ := pzw.Create(name)
		_, _ = w.Write([]byte(content))
	}
	_ = pzw.Close()

	var impBody bytes.Buffer
	impWriter := multipart.NewWriter(&impBody)
	_ = impWriter.WriteField("title", "Dek Uji Annual 2027")
	_ = impWriter.WriteField("render_mode", "text_only")
	pfw, _ := impWriter.CreateFormFile("file", "uji_annual.pptx")
	_, _ = pfw.Write(pptBuf.Bytes())
	_ = impWriter.Close()

	reqImp := httptest.NewRequest("POST", "/api/admin/ppt/import", &impBody)
	reqImp.Header.Set("Content-Type", impWriter.FormDataContentType())
	reqImp.Header.Set("Authorization", "Bearer "+adminJWT)
	respImp, err := fiberApp.Test(reqImp, -1)
	if err != nil || respImp.StatusCode != http.StatusOK {
		t.Fatalf("ppt import failed: err=%v status=%d", err, respImp.StatusCode)
	}
	var impJSON map[string]interface{}
	_ = json.NewDecoder(respImp.Body).Decode(&impJSON)
	deckID := int64(impJSON["data"].(map[string]interface{})["deck"].(map[string]interface{})["id"].(float64))

	code, _ = doJSONReq(t, fiberApp, "POST", "/api/admin/stage/control", adminJWT, map[string]interface{}{
		"mode":             "PPT_SLIDE",
		"ppt_deck_id":      deckID,
		"ppt_slide_number": 1,
	})
	if code != http.StatusOK {
		t.Fatalf("stage PPT_SLIDE control status=%d", code)
	}

	code, pubPPTStage := doJSONReq(t, fiberApp, "GET", "/api/public/stage", "", nil)
	if code != http.StatusOK {
		t.Fatalf("public PPT stage status=%d", code)
	}
	activePPTSlide := pubPPTStage["data"].(map[string]interface{})["active_ppt_slide"].(map[string]interface{})
	if activePPTSlide["title"] != "Paparan Strategi 2027" {
		t.Errorf("unexpected active_ppt_slide title: %v", activePPTSlide["title"])
	}
	if _, leaked := activePPTSlide["notes"]; leaked {
		t.Errorf("speaker notes should not be leaked on /api/public/stage")
	}

	code, _ = doJSONReq(t, fiberApp, "DELETE", "/api/admin/ppt/decks/1", adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("delete PPT deck status=%d", code)
	}
	code, pubAfterDel := doJSONReq(t, fiberApp, "GET", "/api/public/stage", "", nil)
	if code != http.StatusOK {
		t.Fatalf("public stage after delete PPT deck status=%d", code)
	}
	if int64(pubAfterDel["data"].(map[string]interface{})["stage"].(map[string]interface{})["ppt_deck_id"].(float64)) != 0 {
		t.Errorf("expected stale ppt_deck_id to reset to 0 after deletion, got %v", pubAfterDel)
	}

	// 12. Operator Studio: Custom Timer Duration, Real-Time Background Upload & Theme, Full-Image Slide Deck Import
	code, durResp := doJSONReq(t, fiberApp, "POST", "/api/admin/timekeeper/control", adminJWT, map[string]interface{}{
		"action":        "set_duration",
		"session_title": "Diskusi Panel Direksi",
		"duration_sec":  450,
	})
	if code != http.StatusOK {
		t.Fatalf("set_duration status=%d", code)
	}
	if int(durResp["data"].(map[string]interface{})["duration_sec"].(float64)) != 450 {
		t.Errorf("expected custom duration_sec 450, got %v", durResp)
	}

	code, bgCtrl := doJSONReq(t, fiberApp, "POST", "/api/admin/stage/control", adminJWT, map[string]interface{}{
		"bg_preset":        "IMPERIAL_GOLD",
		"bg_overlay_alpha": 60,
		"hide_stage_timer": true,
	})
	if code != http.StatusOK {
		t.Fatalf("stage bg preset status=%d", code)
	}
	bgData := bgCtrl["data"].(map[string]interface{})
	if bgData["bg_preset"] != "IMPERIAL_GOLD" || bgData["hide_stage_timer"] != true {
		t.Errorf("unexpected bg/timer state: %v", bgData)
	}

	var samplePNG bytes.Buffer
	_ = png.Encode(&samplePNG, image.NewRGBA(image.Rect(0, 0, 4, 4)))

	var bgBody bytes.Buffer
	bgW := multipart.NewWriter(&bgBody)
	bfw, _ := bgW.CreateFormFile("file", "gala_bg.png")
	_, _ = bfw.Write(samplePNG.Bytes())
	_ = bgW.Close()

	reqBg := httptest.NewRequest("POST", "/api/admin/stage/background", &bgBody)
	reqBg.Header.Set("Content-Type", bgW.FormDataContentType())
	reqBg.Header.Set("Authorization", "Bearer "+adminJWT)
	respBg, err := fiberApp.Test(reqBg, -1)
	if err != nil || respBg.StatusCode != http.StatusOK {
		t.Fatalf("stage background upload failed: err=%v status=%d", err, respBg.StatusCode)
	}

	var imgDeckBody bytes.Buffer
	imgW := multipart.NewWriter(&imgDeckBody)
	_ = imgW.WriteField("title", "Slide Gambar Full")
	f1, _ := imgW.CreateFormFile("files", "01_Cover.png")
	_, _ = f1.Write(samplePNG.Bytes())
	f2, _ := imgW.CreateFormFile("files", "02_Grafik.png")
	_, _ = f2.Write(samplePNG.Bytes())
	_ = imgW.Close()

	reqImgDeck := httptest.NewRequest("POST", "/api/admin/ppt/import-images", &imgDeckBody)
	reqImgDeck.Header.Set("Content-Type", imgW.FormDataContentType())
	reqImgDeck.Header.Set("Authorization", "Bearer "+adminJWT)
	respImgDeck, err := fiberApp.Test(reqImgDeck, -1)
	if err != nil || respImgDeck.StatusCode != http.StatusOK {
		t.Fatalf("ppt image deck import failed: err=%v status=%d", err, respImgDeck.StatusCode)
	}
	var imgDeckJSON map[string]interface{}
	_ = json.NewDecoder(respImgDeck.Body).Decode(&imgDeckJSON)
	slidesSlice := imgDeckJSON["data"].(map[string]interface{})["slides"].([]interface{})
	if len(slidesSlice) != 2 || slidesSlice[0].(map[string]interface{})["layout_hint"] != "FULL_IMAGE" {
		t.Errorf("expected 2 FULL_IMAGE slides, got %v", slidesSlice)
	}

	// 13. Reusable Custom Grand Launching + Excel (.xlsx) Template Download & Import for Rundown & Quiz
	code, lnResp := doJSONReq(t, fiberApp, "POST", "/api/admin/stage/control", adminJWT, map[string]interface{}{
		"mode":                  "LAUNCHING",
		"launch_step":           0,
		"launch_kicker":         "PELUNCURAN PRODUK BARU 2028",
		"launch_pre_title":      "MEMPERKENALKAN INOVASI TERBARU",
		"launch_title":          "ELOK NEXTGEN",
		"launch_subtitle":       "Visionary · Fast · Reliable",
		"launch_countdown_from": 5,
	})
	if code != http.StatusOK {
		t.Fatalf("custom launching control status=%d", code)
	}
	lnData := lnResp["data"].(map[string]interface{})
	if lnData["launch_title"] != "ELOK NEXTGEN" || int(lnData["launch_countdown_from"].(float64)) != 5 {
		t.Errorf("unexpected custom launching state: %v", lnData)
	}

	reqTmplR := httptest.NewRequest("GET", "/api/admin/templates/rundown.xlsx", nil)
	reqTmplR.Header.Set("Authorization", "Bearer "+adminJWT)
	respTmplR, err := fiberApp.Test(reqTmplR, -1)
	if err != nil || respTmplR.StatusCode != http.StatusOK {
		t.Fatalf("template rundown.xlsx failed: err=%v status=%d", err, respTmplR.StatusCode)
	}
	tmplRBytes, _ := io.ReadAll(respTmplR.Body)

	var rdImpBody bytes.Buffer
	rdW := multipart.NewWriter(&rdImpBody)
	_ = rdW.WriteField("mode", "replace")
	rdf, _ := rdW.CreateFormFile("file", "rundown.xlsx")
	_, _ = rdf.Write(tmplRBytes)
	_ = rdW.Close()
	reqRdImp := httptest.NewRequest("POST", "/api/admin/rundown/import", &rdImpBody)
	reqRdImp.Header.Set("Content-Type", rdW.FormDataContentType())
	reqRdImp.Header.Set("Authorization", "Bearer "+adminJWT)
	respRdImp, err := fiberApp.Test(reqRdImp, -1)
	if err != nil || respRdImp.StatusCode != http.StatusOK {
		t.Fatalf("rundown xlsx import failed: err=%v status=%d", err, respRdImp.StatusCode)
	}

	reqTmplQ := httptest.NewRequest("GET", "/api/admin/templates/quiz.xlsx", nil)
	reqTmplQ.Header.Set("Authorization", "Bearer "+adminJWT)
	respTmplQ, err := fiberApp.Test(reqTmplQ, -1)
	if err != nil || respTmplQ.StatusCode != http.StatusOK {
		t.Fatalf("template quiz.xlsx failed: err=%v status=%d", err, respTmplQ.StatusCode)
	}
	tmplQBytes, _ := io.ReadAll(respTmplQ.Body)

	var qImpBody bytes.Buffer
	qW := multipart.NewWriter(&qImpBody)
	_ = qW.WriteField("mode", "replace")
	qf, _ := qW.CreateFormFile("file", "quiz.xlsx")
	_, _ = qf.Write(tmplQBytes)
	_ = qW.Close()
	reqQImp := httptest.NewRequest("POST", "/api/admin/quiz/import", &qImpBody)
	reqQImp.Header.Set("Content-Type", qW.FormDataContentType())
	reqQImp.Header.Set("Authorization", "Bearer "+adminJWT)
	respQImp, err := fiberApp.Test(reqQImp, -1)
	if err != nil || respQImp.StatusCode != http.StatusOK {
		t.Fatalf("quiz xlsx import failed: err=%v status=%d", err, respQImp.StatusCode)
	}

	// 14. Acara Studio: ATK Checklist, Rundown Exec Status, Participants XLSX Import, Acara Checklist CRUD + XLSX Import
	code, _ = doJSONReq(t, fiberApp, "POST", "/api/admin/attendance/toggle", adminJWT, map[string]interface{}{
		"participant_id": 1,
		"session_code":   "ATK",
		"present":        true,
	})
	if code != http.StatusOK {
		t.Fatalf("ATK attendance toggle failed: %d", code)
	}
	code, dashATK := doJSONReq(t, fiberApp, "GET", "/api/admin/dashboard", adminJWT, nil)
	if code != http.StatusOK || int(dashATK["data"].(map[string]interface{})["atk_count"].(float64)) != 1 {
		t.Fatalf("expected atk_count=1 in dashboard, got %v", dashATK)
	}

	code, rdList := doJSONReq(t, fiberApp, "GET", "/api/admin/rundown", adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("admin rundown status=%d", code)
	}
	firstRdID := int64(rdList["data"].([]interface{})[0].(map[string]interface{})["id"].(float64))
	code, rdStat := doJSONReq(t, fiberApp, "POST", fmt.Sprintf("/api/admin/rundown/%d/status", firstRdID), adminJWT, map[string]interface{}{
		"exec_status":    "DONE",
		"committee_note": "Tepat waktu sesuai rundown",
	})
	if code != http.StatusOK || rdStat["data"].(map[string]interface{})["exec_status"] != "DONE" {
		t.Fatalf("rundown status update failed: code=%d resp=%v", code, rdStat)
	}

	reqTmplP := httptest.NewRequest("GET", "/api/admin/templates/participants.xlsx", nil)
	reqTmplP.Header.Set("Authorization", "Bearer "+adminJWT)
	respTmplP, err := fiberApp.Test(reqTmplP, -1)
	if err != nil || respTmplP.StatusCode != http.StatusOK {
		t.Fatalf("template participants.xlsx failed: err=%v status=%d", err, respTmplP.StatusCode)
	}
	tmplPBytes, _ := io.ReadAll(respTmplP.Body)

	var pImpBody bytes.Buffer
	pW := multipart.NewWriter(&pImpBody)
	_ = pW.WriteField("mode", "upsert")
	pf, _ := pW.CreateFormFile("file", "participants.xlsx")
	_, _ = pf.Write(tmplPBytes)
	_ = pW.Close()
	reqPImp := httptest.NewRequest("POST", "/api/admin/participants/import-file", &pImpBody)
	reqPImp.Header.Set("Content-Type", pW.FormDataContentType())
	reqPImp.Header.Set("Authorization", "Bearer "+adminJWT)
	respPImp, err := fiberApp.Test(reqPImp, -1)
	if err != nil || respPImp.StatusCode != http.StatusOK {
		t.Fatalf("participants xlsx import failed: err=%v status=%d", err, respPImp.StatusCode)
	}

	code, chkList := doJSONReq(t, fiberApp, "GET", "/api/admin/acara/checklists", adminJWT, nil)
	if code != http.StatusOK || len(chkList["data"].([]interface{})) == 0 {
		t.Fatalf("expected seeded acara checklists, got code=%d resp=%v", code, chkList)
	}
	firstChkID := int64(chkList["data"].([]interface{})[0].(map[string]interface{})["id"].(float64))
	code, togChk := doJSONReq(t, fiberApp, "POST", fmt.Sprintf("/api/admin/acara/checklists/%d/toggle", firstChkID), adminJWT, nil)
	if code != http.StatusOK || togChk["data"].(map[string]interface{})["is_done"] != true {
		t.Fatalf("toggle acara checklist failed: code=%d resp=%v", code, togChk)
	}

	// 15. Dokumentasi Studio: Batch Photo Upload, List All Photos, Edit Metadata, ZIP Export & Resolutions Moderation
	var pngBuf bytes.Buffer
	testImg := image.NewRGBA(image.Rect(0, 0, 8, 8))
	_ = png.Encode(&pngBuf, testImg)

	var phBody bytes.Buffer
	phW := multipart.NewWriter(&phBody)
	_ = phW.WriteField("category", "Wisuda LDP")
	_ = phW.WriteField("caption", "Momen wisuda LDP batch 1")
	_ = phW.WriteField("uploader_name", "FG Andra")
	_ = phW.WriteField("is_featured", "true")
	ph1, _ := phW.CreateFormFile("photos", "wisuda1.png")
	_, _ = ph1.Write(pngBuf.Bytes())
	ph2, _ := phW.CreateFormFile("photos", "wisuda2.png")
	_, _ = ph2.Write(pngBuf.Bytes())
	_ = phW.Close()

	reqPhBatch := httptest.NewRequest("POST", "/api/admin/photos/batch", &phBody)
	reqPhBatch.Header.Set("Content-Type", phW.FormDataContentType())
	reqPhBatch.Header.Set("Authorization", "Bearer "+adminJWT)
	respPhBatch, err := fiberApp.Test(reqPhBatch, -1)
	if err != nil || respPhBatch.StatusCode != http.StatusOK {
		t.Fatalf("batch photo upload failed: err=%v status=%d", err, respPhBatch.StatusCode)
	}

	code, admPhotos := doJSONReq(t, fiberApp, "GET", "/api/admin/photos", adminJWT, nil)
	if code != http.StatusOK || len(admPhotos["data"].([]interface{})) < 2 {
		t.Fatalf("admin list all photos failed: code=%d resp=%v", code, admPhotos)
	}
	uploadedPhotoID := int64(admPhotos["data"].([]interface{})[0].(map[string]interface{})["id"].(float64))

	code, _ = doJSONReq(t, fiberApp, "PUT", fmt.Sprintf("/api/admin/photos/%d", uploadedPhotoID), adminJWT, map[string]interface{}{
		"caption":     "Caption diperbarui oleh Tim Dokumentasi",
		"is_approved": false,
	})
	if code != http.StatusOK {
		t.Fatalf("update photo meta failed: %d", code)
	}

	reqZip := httptest.NewRequest("GET", "/api/admin/photos/export.zip", nil)
	reqZip.Header.Set("Authorization", "Bearer "+adminJWT)
	respZip, err := fiberApp.Test(reqZip, -1)
	if err != nil || respZip.StatusCode != http.StatusOK || respZip.Header.Get("Content-Type") != "application/zip" {
		t.Fatalf("export photos zip failed: err=%v status=%d ctype=%s", err, respZip.StatusCode, respZip.Header.Get("Content-Type"))
	}

	code, resList := doJSONReq(t, fiberApp, "GET", "/api/admin/resolutions", adminJWT, nil)
	if code != http.StatusOK || resList["data"] == nil {
		t.Fatalf("admin list resolutions failed: code=%d resp=%v", code, resList)
	}

	// 16. Hybrid Photo Wall Config & Audience/Admin Spotlight
	code, _ = doJSONReq(t, fiberApp, "PUT", "/api/admin/settings", adminJWT, map[string]string{
		"wall_source_mode":              "OFFICIAL_FG",
		"wall_animation_style":          "POLAROID_DROP",
		"wall_interval_sec":             "8",
		"wall_grid_limit":               "6",
		"allow_audience_wall_spotlight": "true",
	})
	if code != http.StatusOK {
		t.Fatalf("update wall settings failed: %d", code)
	}
	code, wallDataResp := doJSONReq(t, fiberApp, "GET", "/api/public/wall", "", nil)
	if code != http.StatusOK {
		t.Fatalf("get public wall failed: %d", code)
	}
	wallCfg := wallDataResp["data"].(map[string]interface{})["config"].(map[string]interface{})
	if wallCfg["animation_style"] != "POLAROID_DROP" || wallCfg["source_mode"] != "OFFICIAL_FG" {
		t.Fatalf("unexpected wall config: %v", wallCfg)
	}
	approvedPhotoID := int64(wallDataResp["data"].(map[string]interface{})["photos"].([]interface{})[0].(map[string]interface{})["id"].(float64))
	code, _ = doJSONReq(t, fiberApp, "POST", "/api/public/wall/spotlight", "", map[string]interface{}{
		"photo_id": approvedPhotoID,
		"qr_token": yusufToken,
	})
	if code != http.StatusOK {
		t.Fatalf("public wall spotlight failed: %d", code)
	}
	code, _ = doJSONReq(t, fiberApp, "POST", fmt.Sprintf("/api/admin/photos/%d/spotlight", approvedPhotoID), adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("admin wall spotlight failed: %d", code)
	}
}

func TestCriticalSecurityAndRundownFixes(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := &config.Config{
		Port:              "0",
		FrontendOrigin:    "http://localhost:5173",
		CommitteePasscode: "ELOK2027",
		JWTSecret:         "auto-generated-secret-32-bytes-ok",
		DBPath:            filepath.Join(tmpDir, "test_sec.db"),
		UploadDir:         filepath.Join(tmpDir, "photos"),
		MaterialsDir:      filepath.Join(tmpDir, "materials"),
	}
	db, err := database.ConnectAndMigrate(cfg.DBPath)
	if err != nil {
		t.Fatalf("db init: %v", err)
	}
	defer func() { _ = db.Close() }()
	if err := database.SeedInitialData(db); err != nil {
		t.Fatalf("seed: %v", err)
	}
	persisted, err := database.EnsureJWTSecret(db, cfg.JWTSecret)
	if err != nil {
		t.Fatalf("ensure jwt secret: %v", err)
	}
	cfg.JWTSecret = persisted

	hub := realtime.NewHub()
	fiberApp := NewFiberApp(db, cfg, hub)

	code, loginResp := doJSONReq(t, fiberApp, "POST", "/api/admin/login", "", map[string]string{"passcode": "ELOK2027"})
	if code != http.StatusOK {
		t.Fatalf("admin login status=%d", code)
	}
	adminJWT := loginResp["data"].(map[string]interface{})["token"].(string)

	// 1. Dashboard must NEVER expose system_jwt_secret or raw internal state JSONs
	code, dashResp := doJSONReq(t, fiberApp, "GET", "/api/admin/dashboard", adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("dashboard status=%d", code)
	}
	dashSettings := dashResp["data"].(map[string]interface{})["settings"].(map[string]interface{})
	for _, forbidden := range []string{"system_jwt_secret", "timer_state_json", "quiz_state_json", "stage_state_json"} {
		if _, leaked := dashSettings[forbidden]; leaked {
			t.Fatalf("sensitive setting %q leaked in /api/admin/dashboard!", forbidden)
		}
	}

	// 2. Materials: reject SVG & HTML-in-txt XSS uploads, and enforce is_public on download
	for _, tc := range []struct {
		fname   string
		content string
	}{
		{"banner.svg", `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`},
		{"sneaky.txt", `<svg onload="alert(1)"></svg>`},
	} {
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		_ = w.WriteField("title", tc.fname)
		fw, _ := w.CreateFormFile("file", tc.fname)
		_, _ = fw.Write([]byte(tc.content))
		_ = w.Close()
		req := httptest.NewRequest("POST", "/api/admin/materials", &buf)
		req.Header.Set("Content-Type", w.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+adminJWT)
		resp, err := fiberApp.Test(req, -1)
		if err != nil {
			t.Fatalf("upload %s failed: %v", tc.fname, err)
		}
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("expected 400 rejecting %s, got %d", tc.fname, resp.StatusCode)
		}
	}

	// Private material upload (is_public=false)
	var privBuf bytes.Buffer
	pw := multipart.NewWriter(&privBuf)
	_ = pw.WriteField("title", "Naskah MC Rahasia")
	_ = pw.WriteField("is_public", "false")
	pfw, _ := pw.CreateFormFile("file", "naskah_mc.pdf")
	_, _ = pfw.Write([]byte("%PDF-1.4 committee only"))
	_ = pw.Close()
	reqPriv := httptest.NewRequest("POST", "/api/admin/materials", &privBuf)
	reqPriv.Header.Set("Content-Type", pw.FormDataContentType())
	reqPriv.Header.Set("Authorization", "Bearer "+adminJWT)
	respPriv, err := fiberApp.Test(reqPriv, -1)
	if err != nil || respPriv.StatusCode != http.StatusOK {
		t.Fatalf("private material upload failed: err=%v status=%d", err, respPriv.StatusCode)
	}
	var privJSON map[string]interface{}
	_ = json.NewDecoder(respPriv.Body).Decode(&privJSON)
	privURL := privJSON["data"].(map[string]interface{})["download_url"].(string)

	// Unauthenticated download of private material must return 401
	reqPrivNoAuth := httptest.NewRequest("GET", privURL, nil)
	respPrivNoAuth, _ := fiberApp.Test(reqPrivNoAuth, -1)
	if respPrivNoAuth != nil && respPrivNoAuth.Body != nil {
		_ = respPrivNoAuth.Body.Close()
	}
	if respPrivNoAuth.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401 for unauth private material download, got %d", respPrivNoAuth.StatusCode)
	}

	// Authenticated admin download of private material must succeed with attachment + nosniff
	reqPrivAuth := httptest.NewRequest("GET", privURL, nil)
	reqPrivAuth.Header.Set("Authorization", "Bearer "+adminJWT)
	respPrivAuth, _ := fiberApp.Test(reqPrivAuth, -1)
	if respPrivAuth != nil && respPrivAuth.Body != nil {
		_, _ = io.ReadAll(respPrivAuth.Body)
		_ = respPrivAuth.Body.Close()
	}
	if respPrivAuth.StatusCode != http.StatusOK {
		t.Errorf("expected 200 for auth private material download, got %d", respPrivAuth.StatusCode)
	}
	if respPrivAuth.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("expected nosniff header on material download")
	}
	if !strings.Contains(respPrivAuth.Header.Get("Content-Disposition"), "attachment") {
		t.Errorf("expected attachment Content-Disposition, got %q", respPrivAuth.Header.Get("Content-Disposition"))
	}

	// 3. AdminCreateRundownItem with is_public=false and empty public_title must stay hidden from public event-info
	code, rdCreate := doJSONReq(t, fiberApp, "POST", "/api/admin/rundown", adminJWT, map[string]interface{}{
		"day_label":     "Sabtu, 2 Januari 2027",
		"title":         "Kejutan Rahasia Direksi",
		"public_title":  "",
		"is_public":     false,
		"duration_mins": 10,
	})
	if code != http.StatusOK {
		t.Fatalf("create hidden rundown status=%d", code)
	}
	if rdCreate["data"].(map[string]interface{})["is_public"] != false {
		t.Fatalf("expected created rundown is_public=false, got %v", rdCreate["data"])
	}
	code, pubInfo := doJSONReq(t, fiberApp, "GET", "/api/public/event-info", "", nil)
	if code != http.StatusOK {
		t.Fatalf("event-info status=%d", code)
	}
	rdBytes, _ := json.Marshal(pubInfo["data"].(map[string]interface{})["rundown"])
	if strings.Contains(string(rdBytes), "Kejutan Rahasia Direksi") {
		t.Fatalf("hidden rundown item leaked in public event-info!")
	}
}

func TestFunctionalFixesAndEdgeCases(t *testing.T) {
	fiberApp, cleanup := setupTestApp(t)
	defer cleanup()

	// Admin login
	code, loginRes := doJSONReq(t, fiberApp, "POST", "/api/admin/login", "", map[string]string{
		"passcode": "ELOK2027",
	})
	if code != http.StatusOK {
		t.Fatalf("admin login failed: status=%d", code)
	}
	adminJWT := loginRes["data"].(map[string]interface{})["token"].(string)

	// 1. sanitizeText must preserve '&' without double-escaping to '&amp;'
	code, rdRes := doJSONReq(t, fiberApp, "POST", "/api/admin/rundown", adminJWT, map[string]interface{}{
		"day_label":     "Sabtu, 2 Januari 2027",
		"title":         "Sesi Evaluasi & Tanya Jawab",
		"public_title":  "Evaluasi & Diskusi",
		"is_public":     true,
		"duration_mins": 15,
	})
	if code != http.StatusOK {
		t.Fatalf("create rundown failed: %d", code)
	}
	createdTitle := rdRes["data"].(map[string]interface{})["title"].(string)
	if createdTitle != "Sesi Evaluasi & Tanya Jawab" || strings.Contains(createdTitle, "&amp;") {
		t.Fatalf("expected raw '&' without &amp;, got %q", createdTitle)
	}

	// 2. AdminListRooms includes occupant division, and WAITING clears handover timestamps & names
	code, roomsRes := doJSONReq(t, fiberApp, "GET", "/api/admin/rooms", adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("list rooms status=%d", code)
	}
	rooms := roomsRes["data"].([]interface{})
	if len(rooms) == 0 {
		t.Fatalf("expected seeded rooms")
	}
	firstRoom := rooms[0].(map[string]interface{})
	roomNum := firstRoom["room_number"].(string)
	occupants := firstRoom["occupants"].([]interface{})
	if len(occupants) > 0 {
		if _, hasDiv := occupants[0].(map[string]interface{})["division"]; !hasDiv {
			t.Errorf("expected room occupant to contain division field")
		}
	}

	// Hand over and return, then reset to WAITING
	code, _ = doJSONReq(t, fiberApp, "PUT", "/api/admin/rooms/"+roomNum+"/handover", adminJWT, map[string]interface{}{
		"status":            "RETURNED",
		"picked_up_by_name": "Budi",
		"returned_by_name":  "Budi",
	})
	if code != http.StatusOK {
		t.Fatalf("room RETURNED update failed: %d", code)
	}
	code, _ = doJSONReq(t, fiberApp, "PUT", "/api/admin/rooms/"+roomNum+"/handover", adminJWT, map[string]interface{}{
		"status":            "WAITING",
		"picked_up_by_name": "Budi",
		"returned_by_name":  "Budi",
	})
	if code != http.StatusOK {
		t.Fatalf("room WAITING reset failed: %d", code)
	}
	code, roomsAfterRes := doJSONReq(t, fiberApp, "GET", "/api/admin/rooms", adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("list rooms after reset failed: %d", code)
	}
	waitRoom := roomsAfterRes["data"].([]interface{})[0].(map[string]interface{})
	if (waitRoom["picked_up_at"] != nil && waitRoom["picked_up_at"] != "") || (waitRoom["returned_at"] != nil && waitRoom["returned_at"] != "") {
		t.Errorf("expected timestamps empty/nil after WAITING reset, got picked_up_at=%v returned_at=%v", waitRoom["picked_up_at"], waitRoom["returned_at"])
	}
	if waitRoom["picked_up_by_name"] != "" || waitRoom["returned_by_name"] != "" {
		t.Errorf("expected picked_up_by_name and returned_by_name cleared on WAITING, got %v / %v", waitRoom["picked_up_by_name"], waitRoom["returned_by_name"])
	}

	// 3. AdminStageControl clearing custom_subtitle with "" and GetStageState returns tim_elok_count
	code, stCtrl := doJSONReq(t, fiberApp, "POST", "/api/admin/stage/control", adminJWT, map[string]interface{}{
		"mode":            "CUSTOM_SLIDE",
		"custom_title":    "Halo Elok",
		"custom_subtitle": "",
	})
	if code != http.StatusOK {
		t.Fatalf("stage control clear subtitle status=%d", code)
	}
	if stCtrl["data"].(map[string]interface{})["custom_subtitle"] != "" {
		t.Errorf("expected empty custom_subtitle, got %v", stCtrl["data"].(map[string]interface{})["custom_subtitle"])
	}

	code, pubStage := doJSONReq(t, fiberApp, "GET", "/api/public/stage", "", nil)
	if code != http.StatusOK {
		t.Fatalf("public stage status=%d", code)
	}
	pubStageData := pubStage["data"].(map[string]interface{})
	if _, ok := pubStageData["tim_elok_count"]; !ok {
		t.Errorf("expected tim_elok_count in /api/public/stage response")
	}

	// Upload a PPT image deck, set stage to PPT_SLIDE, delete the deck, verify stage falls back to WELCOME
	var pngBuf bytes.Buffer
	_ = png.Encode(&pngBuf, image.NewRGBA(image.Rect(0, 0, 2, 2)))
	var pptBuf bytes.Buffer
	mw := multipart.NewWriter(&pptBuf)
	_ = mw.WriteField("title", "Temp Deck")
	fw, _ := mw.CreateFormFile("files", "s1.png")
	_, _ = fw.Write(pngBuf.Bytes())
	_ = mw.Close()
	reqPPT := httptest.NewRequest("POST", "/api/admin/ppt/import-images", &pptBuf)
	reqPPT.Header.Set("Content-Type", mw.FormDataContentType())
	reqPPT.Header.Set("Authorization", "Bearer "+adminJWT)
	respPPT, err := fiberApp.Test(reqPPT, -1)
	if err != nil || respPPT.StatusCode != http.StatusOK {
		t.Fatalf("upload ppt failed: err=%v status=%d", err, respPPT.StatusCode)
	}
	var pptRes map[string]interface{}
	_ = json.NewDecoder(respPPT.Body).Decode(&pptRes)
	_ = respPPT.Body.Close()
	deckID := int(pptRes["data"].(map[string]interface{})["deck"].(map[string]interface{})["id"].(float64))

	code, _ = doJSONReq(t, fiberApp, "POST", "/api/admin/stage/control", adminJWT, map[string]interface{}{
		"mode":             "PPT_SLIDE",
		"ppt_deck_id":      deckID,
		"ppt_slide_number": 1,
	})
	if code != http.StatusOK {
		t.Fatalf("stage control PPT_SLIDE failed: %d", code)
	}
	code, _ = doJSONReq(t, fiberApp, "DELETE", fmt.Sprintf("/api/admin/ppt/decks/%d", deckID), adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("delete ppt deck failed: %d", code)
	}
	code, pubStageAfterDel := doJSONReq(t, fiberApp, "GET", "/api/public/stage", "", nil)
	if code != http.StatusOK {
		t.Fatalf("public stage after deck delete failed: %d", code)
	}
	stageObj := pubStageAfterDel["data"].(map[string]interface{})["stage"].(map[string]interface{})
	if stageObj["mode"] != "WELCOME" {
		t.Errorf("expected stage mode fallback to WELCOME after active PPT deck deletion, got %v", stageObj["mode"])
	}

	// 4. Quiz reveal_answer with question_id switches active_question_id, and set_idle hides correct_option
	code, qList := doJSONReq(t, fiberApp, "GET", "/api/admin/quiz/questions", adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("list quiz questions failed: %d", code)
	}
	qs := qList["data"].([]interface{})
	if len(qs) >= 2 {
		q2ID := int(qs[1].(map[string]interface{})["id"].(float64))
		code, revRes := doJSONReq(t, fiberApp, "POST", "/api/admin/quiz/control", adminJWT, map[string]interface{}{
			"action":      "reveal_answer",
			"question_id": q2ID,
		})
		if code != http.StatusOK {
			t.Fatalf("reveal_answer with question_id failed: %d", code)
		}
		if int(revRes["data"].(map[string]interface{})["active_question_id"].(float64)) != q2ID {
			t.Errorf("expected active_question_id=%d after reveal_answer", q2ID)
		}

		// When set_idle or show_leaderboard, public quiz state must hide correct_option
		code, _ = doJSONReq(t, fiberApp, "POST", "/api/admin/quiz/control", adminJWT, map[string]interface{}{
			"action": "set_idle",
		})
		if code != http.StatusOK {
			t.Fatalf("set_idle failed: %d", code)
		}
		code, pubQuiz := doJSONReq(t, fiberApp, "GET", "/api/public/quiz/state", "", nil)
		if code != http.StatusOK {
			t.Fatalf("public quiz state failed: %d", code)
		}
		if aq, ok := pubQuiz["data"].(map[string]interface{})["active_question"].(map[string]interface{}); ok && aq != nil {
			if co, exists := aq["correct_option"]; exists && co != "" {
				t.Errorf("expected correct_option hidden in IDLE state, got %v", co)
			}
		}
	}

	// 5. Dynamic event_dates, contacts_json validation & reflection, participant children sync, and note edit/delete
	code, _ = doJSONReq(t, fiberApp, "PUT", "/api/admin/settings", adminJWT, map[string]string{
		"contacts_json": "not-json",
	})
	if code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid contacts_json, got %d", code)
	}
	code, _ = doJSONReq(t, fiberApp, "PUT", "/api/admin/settings", adminJWT, map[string]string{
		"event_dates":   "Sabtu–Minggu, 9–10 Januari 2027",
		"contacts_json": `[{"name":"Rina","role":"LO Utama","phone":"628123456789"}]`,
	})
	if code != http.StatusOK {
		t.Fatalf("update dynamic settings failed: %d", code)
	}
	code, infoRes := doJSONReq(t, fiberApp, "GET", "/api/public/event-info", "", nil)
	if code != http.StatusOK {
		t.Fatalf("get event-info failed: %d", code)
	}
	infoData := infoRes["data"].(map[string]interface{})
	if infoData["event_dates"] != "Sabtu–Minggu, 9–10 Januari 2027" {
		t.Errorf("expected updated event_dates, got %v", infoData["event_dates"])
	}
	contactsList := infoData["contacts"].([]interface{})
	if len(contactsList) != 1 || contactsList[0].(map[string]interface{})["name"] != "Rina" {
		t.Errorf("expected updated LO contact Rina, got %v", contactsList)
	}

	// Create participant with children_count and save/edit/delete personal session note
	code, cpRes := doJSONReq(t, fiberApp, "POST", "/api/admin/participants", adminJWT, map[string]interface{}{
		"full_name":      "Tamu Uji Keluarga",
		"room_number":    "17",
		"children_count": 2,
		"is_staying":     true,
	})
	if code != http.StatusOK {
		t.Fatalf("create participant failed: %d", code)
	}
	qrTok := cpRes["data"].(map[string]interface{})["qr_token"].(string)

	code, noteCreate := doJSONReq(t, fiberApp, "POST", "/api/public/notes/"+qrTok, "", map[string]interface{}{
		"note_type":   "SESSION_NOTE",
		"session_ref": "Evaluasi 2026",
		"content":     "Target awal 20%",
	})
	if code != http.StatusOK {
		t.Fatalf("create note failed: %d", code)
	}
	noteID := int64(noteCreate["data"].(map[string]interface{})["id"].(float64))

	code, noteUpdate := doJSONReq(t, fiberApp, "POST", "/api/public/notes/"+qrTok, "", map[string]interface{}{
		"id":          noteID,
		"note_type":   "SESSION_NOTE",
		"session_ref": "Evaluasi 2026",
		"content":     "Target direvisi menjadi 25%",
	})
	if code != http.StatusOK || noteUpdate["data"].(map[string]interface{})["content"] != "Target direvisi menjadi 25%" {
		t.Fatalf("update note failed: code=%d res=%v", code, noteUpdate)
	}

	code, _ = doJSONReq(t, fiberApp, "DELETE", fmt.Sprintf("/api/public/notes/%s/%d", qrTok, noteID), "", nil)
	if code != http.StatusOK {
		t.Fatalf("delete note failed: %d", code)
	}
	code, _ = doJSONReq(t, fiberApp, "DELETE", fmt.Sprintf("/api/public/notes/%s/%d", qrTok, noteID), "", nil)
	if code != http.StatusNotFound {
		t.Errorf("expected 404 deleting non-existent note, got %d", code)
	}
}

func uploadMultipartTestFile(t *testing.T, fiberApp *fiber.App, url, bearer, kind, filename string, data []byte) (int, map[string]interface{}) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if kind != "" {
		_ = mw.WriteField("kind", kind)
	}
	fw, err := mw.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	_, _ = fw.Write(data)
	_ = mw.Close()

	req := httptest.NewRequest("POST", url, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := fiberApp.Test(req, -1)
	if err != nil {
		t.Fatalf("upload %s failed: %v", url, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out map[string]interface{}
	_ = json.Unmarshal(raw, &out)
	return resp.StatusCode, out
}

func TestVenue3DCRUDAndPrivacyLock(t *testing.T) {
	fiberApp, cleanup := setupTestApp(t)
	defer cleanup()

	// Check-in a participant to get their qr_token
	code, lookup := doJSONReq(t, fiberApp, "GET", "/api/public/participants/lookup?q=Yusuf", "", nil)
	if code != http.StatusOK {
		t.Fatalf("lookup failed: %d", code)
	}
	yusufID := int64(lookup["data"].([]interface{})[0].(map[string]interface{})["id"].(float64))
	code, checkin := doJSONReq(t, fiberApp, "POST", "/api/public/checkin/self", "", map[string]interface{}{
		"participant_id": yusufID,
		"checkin_code":   testCheckinCode(t, fiberApp),
	})
	if code != http.StatusOK {
		t.Fatalf("checkin failed: %d", code)
	}
	yusufToken := checkin["data"].(map[string]interface{})["qr_token"].(string)

	// 1. Public venue-3d BEFORE room_reveal_enabled must hide room assignments & occupants
	code, pubBefore := doJSONReq(t, fiberApp, "GET", "/api/public/venue-3d?qr_token="+yusufToken, "", nil)
	if code != http.StatusOK {
		t.Fatalf("public venue-3d failed: %d", code)
	}
	dBefore := pubBefore["data"].(map[string]interface{})
	if dBefore["room_revealed"] != false {
		t.Fatalf("expected room_revealed=false initially")
	}
	myProf := dBefore["my_profile"].(map[string]interface{})
	if myProf["room_number"] != nil {
		t.Fatalf("my_profile.room_number leaked before room reveal: %v", myProf["room_number"])
	}
	hRooms := dBefore["hotel_rooms"].([]interface{})
	if len(hRooms) == 0 {
		t.Fatalf("expected hotel_rooms shells")
	}
	firstRoom := hRooms[0].(map[string]interface{})
	if _, hasOcc := firstRoom["occupants"]; hasOcc {
		t.Fatalf("occupants leaked in public venue-3d before room reveal!")
	}
	activeSpace := dBefore["active_space"].(map[string]interface{})
	defaultID := int64(activeSpace["id"].(float64))
	if activeSpace["name"] != "Ballroom ASTON" {
		t.Errorf("expected seeded space Ballroom ASTON, got %v", activeSpace["name"])
	}

	// 2. Unauthenticated admin access rejected
	code, _ = doJSONReq(t, fiberApp, "POST", "/api/admin/venue-3d", "", map[string]interface{}{"name": "Hack"})
	if code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauth venue-3d create, got %d", code)
	}

	// Login as Admin/Operator
	code, loginRes := doJSONReq(t, fiberApp, "POST", "/api/admin/login", "", map[string]interface{}{"passcode": "ELOK2027"})
	if code != http.StatusOK {
		t.Fatalf("admin login failed: %d", code)
	}
	adminJWT := loginRes["data"].(map[string]interface{})["token"].(string)

	// 3. Reject fake .glb (HTML payload disguised as .glb)
	code, _ = uploadMultipartTestFile(t, fiberApp, "/api/admin/venue-3d/upload", adminJWT, "model", "evil.glb", []byte("<script>alert(1)</script>"))
	if code != http.StatusBadRequest {
		t.Fatalf("expected 400 for fake glb upload, got %d", code)
	}

	// 4. Accept valid minimal glTF 2.0 binary header (.glb) & valid PNG photo
	validGLB := []byte{'g', 'l', 'T', 'F', 2, 0, 0, 0, 12, 0, 0, 0}
	code, glbUp := uploadMultipartTestFile(t, fiberApp, "/api/admin/venue-3d/upload", adminJWT, "model", "hall.glb", validGLB)
	if code != http.StatusOK {
		t.Fatalf("valid glb upload failed: %d %v", code, glbUp)
	}
	glbURL := glbUp["data"].(map[string]interface{})["url"].(string)

	var pngBuf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	_ = png.Encode(&pngBuf, img)
	code, photoUp := uploadMultipartTestFile(t, fiberApp, "/api/admin/venue-3d/upload", adminJWT, "photo", "room.png", pngBuf.Bytes())
	if code != http.StatusOK {
		t.Fatalf("valid photo upload failed: %d %v", code, photoUp)
	}
	photoURL := photoUp["data"].(map[string]interface{})["url"].(string)

	// 5. Create new imported 3D space, edit it, activate it, and delete default space
	code, createRes := doJSONReq(t, fiberApp, "POST", "/api/admin/venue-3d", adminJWT, map[string]interface{}{
		"name":          "Grand Ballroom Custom",
		"source_type":   "GLB",
		"layout_type":   "round",
		"seat_capacity": 42,
		"floor_label":   "Lantai 3",
		"model_url":     glbURL,
		"photo_url":     photoURL,
		"is_active":     true,
		"pins": []map[string]interface{}{
			{"id": "P1", "code": "M1", "title": "Meja Utama", "table_label": "Meja Direksi - 01", "x": 1.5, "y": 1.9, "z": -2.0},
		},
	})
	if code != http.StatusOK {
		t.Fatalf("create venue space failed: %d %v", code, createRes)
	}
	newSpaceID := int64(createRes["data"].(map[string]interface{})["id"].(float64))

	code, updRes := doJSONReq(t, fiberApp, "PUT", fmt.Sprintf("/api/admin/venue-3d/%d", newSpaceID), adminJWT, map[string]interface{}{
		"name":          "Grand Ballroom Final",
		"source_type":   "GLB",
		"layout_type":   "class",
		"seat_capacity": 45,
		"floor_label":   "Lantai 3",
		"model_url":     glbURL,
		"photo_url":     photoURL,
		"pins": []map[string]interface{}{
			{"id": "P1", "code": "M1", "title": "Meja Direksi", "table_label": "Meja Direksi - 01", "x": 0, "y": 1.9, "z": -3.0},
		},
		"kit_items": []map[string]interface{}{
			{"id": "shirt", "label": "Kemeja & Jersey 2027", "part": "shirt"},
		},
	})
	if code != http.StatusOK || updRes["data"].(map[string]interface{})["name"] != "Grand Ballroom Final" {
		t.Fatalf("update venue space failed: %d %v", code, updRes)
	}

	// Delete the seeded default space — confirming nothing is hardcoded!
	code, _ = doJSONReq(t, fiberApp, "DELETE", fmt.Sprintf("/api/admin/venue-3d/%d", defaultID), adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("delete seeded space failed: %d", code)
	}

	// Enable room reveal and verify public venue-3d reflects both the new active space and unlocked room occupants
	code, _ = doJSONReq(t, fiberApp, "PUT", "/api/admin/settings", adminJWT, map[string]string{
		"room_reveal_enabled": "true",
	})
	if code != http.StatusOK {
		t.Fatalf("enable room reveal failed: %d", code)
	}

	code, pubAfter := doJSONReq(t, fiberApp, "GET", "/api/public/venue-3d?qr_token="+yusufToken, "", nil)
	if code != http.StatusOK {
		t.Fatalf("public venue-3d after reveal failed: %d", code)
	}
	dAfter := pubAfter["data"].(map[string]interface{})
	if dAfter["room_revealed"] != true {
		t.Fatalf("expected room_revealed=true after unlock")
	}
	actAfter := dAfter["active_space"].(map[string]interface{})
	if actAfter["name"] != "Grand Ballroom Final" {
		t.Fatalf("expected active space 'Grand Ballroom Final', got %v", actAfter["name"])
	}
	profAfter := dAfter["my_profile"].(map[string]interface{})
	if profAfter["room_number"] != "01" {
		t.Errorf("expected Yusuf room_number='01' after unlock, got %v", profAfter["room_number"])
	}
}

func TestAudioTracksCRUDUploadValidationAndCue(t *testing.T) {
	fiberApp, cleanup := setupTestApp(t)
	defer cleanup()

	code, loginResp := doJSONReq(t, fiberApp, "POST", "/api/admin/login", "", map[string]string{
		"passcode": "ELOK2027",
	})
	if code != http.StatusOK {
		t.Fatalf("admin login failed: %d", code)
	}
	adminJWT := loginResp["data"].(map[string]interface{})["token"].(string)

	// 1. Spoofed non-audio file (.mp3 extension with HTML content) must be rejected (400)
	{
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw, _ := mw.CreateFormFile("file", "fake.mp3")
		_, _ = fw.Write([]byte("<html><script>alert(1)</script></html>"))
		_ = mw.Close()
		req := httptest.NewRequest("POST", "/api/admin/audio/upload", &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+adminJWT)
		resp, err := fiberApp.Test(req, -1)
		if err != nil {
			t.Fatalf("spoofed audio upload err: %v", err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400 for spoofed audio upload, got %d", resp.StatusCode)
		}
	}

	// 2. Valid WAV file header upload succeeds
	var trackID int64
	{
		// Minimal valid RIFF/WAVE header (44 bytes)
		wavBytes := make([]byte, 44)
		copy(wavBytes[0:4], "RIFF")
		copy(wavBytes[8:12], "WAVE")
		copy(wavBytes[12:16], "fmt ")
		copy(wavBytes[36:40], "data")

		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		_ = mw.WriteField("title", "Awarding Walk-In")
		_ = mw.WriteField("channel", "BGM")
		_ = mw.WriteField("category", "Awarding")
		_ = mw.WriteField("duration_sec", "95.5")
		fw, _ := mw.CreateFormFile("file", "awarding.wav")
		_, _ = fw.Write(wavBytes)
		_ = mw.Close()

		req := httptest.NewRequest("POST", "/api/admin/audio/upload", &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		req.Header.Set("Authorization", "Bearer "+adminJWT)
		resp, err := fiberApp.Test(req, -1)
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("valid wav upload failed: err=%v status=%d", err, resp.StatusCode)
		}
		var out map[string]interface{}
		_ = json.NewDecoder(resp.Body).Decode(&out)
		_ = resp.Body.Close()
		data := out["data"].(map[string]interface{})
		trackID = int64(data["id"].(float64))
		if data["title"] != "Awarding Walk-In" || data["channel"] != "BGM" {
			t.Fatalf("unexpected uploaded audio metadata: %v", data)
		}
	}

	// 3. Update trim, volume, fade, loop, speed, hotkey
	code, _ = doJSONReq(t, fiberApp, "PUT", fmt.Sprintf("/api/admin/audio/tracks/%d", trackID), adminJWT, map[string]interface{}{
		"title":         "Awarding Reff Cut",
		"channel":       "BGM",
		"category":      "Awarding",
		"duration_sec":  95.5,
		"trim_start_sec": 30.0,
		"trim_end_sec":  75.0,
		"default_vol":   1.1,
		"fade_in_sec":   2.5,
		"fade_out_sec":  3.0,
		"loop_enabled":  true,
		"playback_rate": 1.05,
		"hotkey":        "1",
	})
	if code != http.StatusOK {
		t.Fatalf("update audio track failed: %d", code)
	}

	// 4. List verifies persisted updates
	code, listRes := doJSONReq(t, fiberApp, "GET", "/api/admin/audio/tracks", adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("list audio tracks failed: %d", code)
	}
	tracks := listRes["data"].([]interface{})
	if len(tracks) != 10 {
		t.Fatalf("expected 10 audio tracks (9 seeded + 1 uploaded), got %d", len(tracks))
	}
	tr := tracks[0].(map[string]interface{})
	if tr["title"] != "Awarding Reff Cut" || tr["trim_start_sec"].(float64) != 30.0 || tr["trim_end_sec"].(float64) != 75.0 {
		t.Fatalf("updated track mismatch: %v", tr)
	}

	// 5. Dispatch live audio cue via SSE
	code, _ = doJSONReq(t, fiberApp, "POST", "/api/admin/audio/cue", adminJWT, map[string]interface{}{
		"action": "play_synth",
		"synth":  "fanfare",
	})
	if code != http.StatusOK {
		t.Fatalf("dispatch audio cue failed: %d", code)
	}

	// 6. Delete track cleans up DB row
	code, _ = doJSONReq(t, fiberApp, "DELETE", fmt.Sprintf("/api/admin/audio/tracks/%d", trackID), adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("delete audio track failed: %d", code)
	}
}

func TestWebPushVAPIDSubscribeAndDispatch(t *testing.T) {
	fiberApp, cleanup := setupTestApp(t)
	defer cleanup()

	// 1. Public VAPID key is auto-generated and stable
	code, keyResp1 := doJSONReq(t, fiberApp, "GET", "/api/public/push/vapid-key", "", nil)
	if code != http.StatusOK {
		t.Fatalf("get vapid key failed: %d", code)
	}
	pub1 := keyResp1["data"].(map[string]interface{})["public_key"].(string)
	if len(pub1) < 20 {
		t.Fatalf("expected valid vapid public key, got %q", pub1)
	}
	code, keyResp2 := doJSONReq(t, fiberApp, "GET", "/api/public/push/vapid-key", "", nil)
	if code != http.StatusOK || keyResp2["data"].(map[string]interface{})["public_key"].(string) != pub1 {
		t.Fatalf("expected persisted stable vapid public key")
	}

	// 2. Admin login + ensure vapid_private_key never leaks in dashboard
	code, loginResp := doJSONReq(t, fiberApp, "POST", "/api/admin/login", "", map[string]string{"passcode": "ELOK2027"})
	if code != http.StatusOK {
		t.Fatalf("admin login failed: %d", code)
	}
	adminJWT := loginResp["data"].(map[string]interface{})["token"].(string)

	code, dashResp := doJSONReq(t, fiberApp, "GET", "/api/admin/dashboard", adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("dashboard failed: %d", code)
	}
	dashSettings := dashResp["data"].(map[string]interface{})["settings"].(map[string]interface{})
	if _, leaked := dashSettings["vapid_private_key"]; leaked {
		t.Fatalf("vapid_private_key leaked in dashboard settings!")
	}

	// 3. Subscribe a test device linked to a seeded participant
	code, pList := doJSONReq(t, fiberApp, "GET", "/api/admin/participants", adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("list participants failed: %d", code)
	}
	firstP := pList["data"].([]interface{})[0].(map[string]interface{})
	firstID := int64(firstP["id"].(float64))
	firstToken := firstP["qr_token"].(string)

	code, _ = doJSONReq(t, fiberApp, "POST", "/api/public/push/subscribe", "", map[string]interface{}{
		"endpoint": "https://push.example.invalid/sub/test-device-1",
		"keys": map[string]string{
			"p256dh": "BTestPublicKeyPlaceholder1234567890",
			"auth":   "TestAuthSecret123",
		},
		"qr_token": firstToken,
	})
	if code != http.StatusOK {
		t.Fatalf("subscribe push failed: %d", code)
	}

	// 4. Admin status sees 1 subscription linked to firstID
	code, stResp := doJSONReq(t, fiberApp, "GET", "/api/admin/push/status", adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("admin push status failed: %d", code)
	}
	stData := stResp["data"].(map[string]interface{})
	if int(stData["total_subscriptions"].(float64)) != 1 || int(stData["unique_participants"].(float64)) != 1 {
		t.Fatalf("unexpected push status counts: %v", stData)
	}

	// 5. Unsubscribe removes the endpoint cleanly (before dispatch so test makes zero outbound network calls)
	code, _ = doJSONReq(t, fiberApp, "POST", "/api/public/push/unsubscribe", "", map[string]string{
		"endpoint": "https://push.example.invalid/sub/test-device-1",
	})
	if code != http.StatusOK {
		t.Fatalf("unsubscribe failed: %d", code)
	}

	// 6. Dispatch Colek notification to specific participant and verify push_logs recorded
	code, sendResp := doJSONReq(t, fiberApp, "POST", "/api/admin/push/send", adminJWT, map[string]interface{}{
		"title":           "Panggilan Ballroom",
		"body":            "Sesi segera dimulai 5 menit lagi!",
		"target_type":     "PARTICIPANT",
		"participant_ids": []int64{firstID},
		"urgent":          true,
		"sent_by":         "Acara",
	})
	if code != http.StatusOK {
		t.Fatalf("admin send push failed: %d resp=%v", code, sendResp)
	}

	code, stAfter := doJSONReq(t, fiberApp, "GET", "/api/admin/push/status", adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("admin push status after send failed: %d", code)
	}
	logs := stAfter["data"].(map[string]interface{})["recent_logs"].([]interface{})
	if len(logs) != 1 {
		t.Fatalf("expected 1 push log recorded, got %d", len(logs))
	}
}

func TestSharedHostingModeSyncAndStreamShortCircuit(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := &config.Config{
		Port:              "0",
		FrontendOrigin:    "https://erp.elokprinting.com",
		CommitteePasscode: "ELOK2027",
		JWTSecret:         "shared-hosting-test-secret-32-bytes",
		DBPath:            filepath.Join(tmpDir, "shared.db"),
		UploadDir:         filepath.Join(tmpDir, "photos"),
		MaterialsDir:      filepath.Join(tmpDir, "materials"),
		SharedHostingMode: true,
	}
	db, err := database.ConnectAndMigrate(cfg.DBPath)
	if err != nil {
		t.Fatalf("db init: %v", err)
	}
	defer func() { _ = db.Close() }()
	if err := database.SeedInitialData(db); err != nil {
		t.Fatalf("seed: %v", err)
	}
	hub := realtime.NewHub()
	fiberApp := NewFiberApp(db, cfg, hub)

	// 1. /api/public/event-info advertises realtime_mode=polling
	code, infoResp := doJSONReq(t, fiberApp, "GET", "/api/public/event-info", "", nil)
	if code != http.StatusOK {
		t.Fatalf("event-info failed: %d", code)
	}
	if infoResp["data"].(map[string]interface{})["realtime_mode"] != "polling" {
		t.Fatalf("expected realtime_mode=polling, got %v", infoResp["data"])
	}

	// 2. /api/public/stream returns immediately in SharedHostingMode without holding an Entry Process
	code, streamResp := doJSONReq(t, fiberApp, "GET", "/api/public/stream", "", nil)
	if code != http.StatusOK || streamResp["data"].(map[string]interface{})["realtime_mode"] != "polling" {
		t.Fatalf("expected /stream short-circuit JSON in shared hosting mode, got code=%d resp=%v", code, streamResp)
	}

	// 3. /api/public/sync returns lightweight snapshot + latest push alert
	code, loginResp := doJSONReq(t, fiberApp, "POST", "/api/admin/login", "", map[string]string{"passcode": "ELOK2027"})
	if code != http.StatusOK {
		t.Fatalf("login failed: %d", code)
	}
	adminJWT := loginResp["data"].(map[string]interface{})["token"].(string)

	code, _ = doJSONReq(t, fiberApp, "POST", "/api/admin/push/send", adminJWT, map[string]interface{}{
		"title":       "Waktunya Makan",
		"body":        "Silakan menuju Ruang Makan Lantai 1",
		"target_type": "ALL",
		"urgent":      true,
	})
	if code != http.StatusOK {
		t.Fatalf("push send failed: %d", code)
	}

	code, syncResp := doJSONReq(t, fiberApp, "GET", "/api/public/sync", "", nil)
	if code != http.StatusOK {
		t.Fatalf("sync failed: %d", code)
	}
	syncData := syncResp["data"].(map[string]interface{})
	alert, ok := syncData["latest_push_alert"].(map[string]interface{})
	if !ok || alert["title"] != "Waktunya Makan" {
		t.Fatalf("expected latest_push_alert in /api/public/sync, got %v", syncData["latest_push_alert"])
	}
}

func TestPhotoboothTemplateCRUD(t *testing.T) {
	fiberApp, cleanup := setupTestApp(t)
	defer cleanup()

	// 1. Public endpoint starts with the 3 official 9:16 Xpansion PNG templates (Sky Cloud, Blue Wave, Purple Ribbon)
	code, pubResp := doJSONReq(t, fiberApp, "GET", "/api/public/photobooth/templates", "", nil)
	if code != http.StatusOK {
		t.Fatalf("public photobooth templates status=%d", code)
	}
	pubList := pubResp["data"].([]interface{})
	if len(pubList) != 3 {
		t.Fatalf("expected 3 seeded official photobooth templates, got %d", len(pubList))
	}
	first := pubList[0].(map[string]interface{})
	second := pubList[1].(map[string]interface{})
	third := pubList[2].(map[string]interface{})
	if first["slug"] != "xpansion_story_sky" || first["is_default"] != true || first["image_url"] != "/photobooth/xpansion-story-sky.png" {
		t.Fatalf("unexpected first template: %v", first)
	}
	if second["slug"] != "xpansion_story_wave" || second["image_url"] != "/photobooth/xpansion-story-wave.png" {
		t.Fatalf("unexpected second template: %v", second)
	}
	if third["slug"] != "xpansion_story_ribbon" || third["layout_scope"] != "story1" || third["image_url"] != "/photobooth/xpansion-story-ribbon.png" {
		t.Fatalf("unexpected third template: %v", third)
	}

	// 2. Admin login
	code, loginResp := doJSONReq(t, fiberApp, "POST", "/api/admin/login", "", map[string]string{"passcode": "ELOK2027"})
	if code != http.StatusOK {
		t.Fatalf("admin login status=%d", code)
	}
	adminJWT := loginResp["data"].(map[string]interface{})["token"].(string)

	// 3. Upload a custom PNG photobooth template and set as default
	var pngBuf bytes.Buffer
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	var mpBuf bytes.Buffer
	w := multipart.NewWriter(&mpBuf)
	_ = w.WriteField("name", "Bingkai Gala Malam")
	_ = w.WriteField("subtitle", "Edisi Wisuda LDP")
	_ = w.WriteField("kind", "CUSTOM_OVERLAY")
	_ = w.WriteField("layout_scope", "strip3")
	_ = w.WriteField("is_default", "true")
	fw, _ := w.CreateFormFile("image", "gala.png")
	_, _ = fw.Write(pngBuf.Bytes())
	_ = w.Close()

	req := httptest.NewRequest("POST", "/api/admin/photobooth/templates", &mpBuf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+adminJWT)
	resp, err := fiberApp.Test(req, -1)
	if err != nil {
		t.Fatalf("create template req failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		t.Fatalf("create template status=%d body=%s", resp.StatusCode, string(raw))
	}
	var createOut map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&createOut)
	created := createOut["data"].(map[string]interface{})
	customID := int64(created["id"].(float64))
	if created["is_default"] != true || !strings.HasPrefix(created["image_url"].(string), "/uploads/photobooth/") {
		t.Fatalf("unexpected created template: %v", created)
	}

	// 4. Public now returns 4 templates with custom template first (default)
	code, pubResp2 := doJSONReq(t, fiberApp, "GET", "/api/public/photobooth/templates", "", nil)
	if code != http.StatusOK {
		t.Fatalf("public list after create status=%d", code)
	}
	pubList2 := pubResp2["data"].([]interface{})
	if len(pubList2) != 4 || int64(pubList2[0].(map[string]interface{})["id"].(float64)) != customID {
		t.Fatalf("expected custom template to be default first, got %v", pubList2)
	}

	// 5. Delete custom template -> official Sky Cloud restored as default
	code, _ = doJSONReq(t, fiberApp, "DELETE", fmt.Sprintf("/api/admin/photobooth/templates/%d", customID), adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("delete custom template status=%d", code)
	}
	code, pubResp3 := doJSONReq(t, fiberApp, "GET", "/api/public/photobooth/templates", "", nil)
	if code != http.StatusOK {
		t.Fatalf("public list after delete status=%d", code)
	}
	pubList3 := pubResp3["data"].([]interface{})
	if len(pubList3) != 3 || pubList3[0].(map[string]interface{})["is_default"] != true {
		t.Fatalf("expected 3 official templates with first restored as default, got %v", pubList3)
	}
}

func TestMultiProjectorStageControl(t *testing.T) {
	fiberApp, cleanup := setupTestApp(t)
	defer cleanup()

	// 1. Default screens 1..4 have independent preset modes
	code, s2Resp := doJSONReq(t, fiberApp, "GET", "/api/public/stage?screen=2", "", nil)
	if code != http.StatusOK {
		t.Fatalf("get stage screen=2 status=%d", code)
	}
	s2 := s2Resp["data"].(map[string]interface{})["stage"].(map[string]interface{})
	if s2["mode"] != "TIMER_FOCUS" || int(s2["screen_id"].(float64)) != 2 {
		t.Fatalf("expected screen 2 default TIMER_FOCUS, got %v", s2)
	}

	code, s3Resp := doJSONReq(t, fiberApp, "GET", "/api/public/stage?screen=3", "", nil)
	if code != http.StatusOK {
		t.Fatalf("get stage screen=3 status=%d", code)
	}
	s3 := s3Resp["data"].(map[string]interface{})["stage"].(map[string]interface{})
	if s3["mode"] != "PHOTO_WALL" {
		t.Fatalf("expected screen 3 default PHOTO_WALL, got %v", s3)
	}

	// 2. Admin login
	code, loginResp := doJSONReq(t, fiberApp, "POST", "/api/admin/login", "", map[string]string{"passcode": "ELOK2027"})
	if code != http.StatusOK {
		t.Fatalf("admin login status=%d", code)
	}
	adminJWT := loginResp["data"].(map[string]interface{})["token"].(string)

	// 3. Update P2 independently (rename + mode + blackout) without affecting P1
	code, _ = doJSONReq(t, fiberApp, "POST", "/api/admin/stage/control", adminJWT, map[string]interface{}{
		"screen_id":    2,
		"screen_label": "Samping Kanan",
		"mode":         "QUIZ_LIVE",
		"blackout":     true,
	})
	if code != http.StatusOK {
		t.Fatalf("update P2 status=%d", code)
	}

	code, s2After := doJSONReq(t, fiberApp, "GET", "/api/public/stage?screen=2", "", nil)
	if code != http.StatusOK {
		t.Fatalf("get P2 after update status=%d", code)
	}
	st2 := s2After["data"].(map[string]interface{})["stage"].(map[string]interface{})
	if st2["mode"] != "QUIZ_LIVE" || st2["screen_label"] != "Samping Kanan" || st2["blackout"] != true {
		t.Fatalf("unexpected P2 state: %v", st2)
	}

	code, s1After := doJSONReq(t, fiberApp, "GET", "/api/public/stage?screen=1", "", nil)
	if code != http.StatusOK {
		t.Fatalf("get P1 status=%d", code)
	}
	st1 := s1After["data"].(map[string]interface{})["stage"].(map[string]interface{})
	if st1["mode"] == "QUIZ_LIVE" || st1["blackout"] == true {
		t.Fatalf("P1 should remain isolated from P2 changes: %v", st1)
	}

	// 4. Apply All (P1-P4) for synchronized Grand Launching while keeping custom labels
	code, _ = doJSONReq(t, fiberApp, "POST", "/api/admin/stage/control", adminJWT, map[string]interface{}{
		"screen_id":   1,
		"apply_all":   true,
		"mode":        "LAUNCHING",
		"launch_step": 3,
		"blackout":    false,
	})
	if code != http.StatusOK {
		t.Fatalf("apply_all launching status=%d", code)
	}

	code, s4After := doJSONReq(t, fiberApp, "GET", "/api/public/stage?screen=4", "", nil)
	if code != http.StatusOK {
		t.Fatalf("get P4 after apply_all status=%d", code)
	}
	screensMap := s4After["data"].(map[string]interface{})["screens"].(map[string]interface{})
	for _, k := range []string{"1", "2", "3", "4"} {
		sc := screensMap[k].(map[string]interface{})
		if sc["mode"] != "LAUNCHING" || sc["blackout"] == true {
			t.Fatalf("expected screen %s to be LAUNCHING & un-blacked-out, got %v", k, sc)
		}
	}
	if screensMap["2"].(map[string]interface{})["screen_label"] != "Samping Kanan" {
		t.Fatalf("apply_all overwrote P2 custom screen_label: %v", screensMap["2"])
	}
}

func TestStageVideoUploadPlayAndDelete(t *testing.T) {
	fiberApp, cleanup := setupTestApp(t)
	defer cleanup()

	code, loginResp := doJSONReq(t, fiberApp, "POST", "/api/admin/login", "", map[string]string{
		"passcode": "ELOK2027",
	})
	if code != http.StatusOK {
		t.Fatalf("admin login status=%d", code)
	}
	adminJWT := loginResp["data"].(map[string]interface{})["token"].(string)

	// 1. Reject non-video file
	var badBody bytes.Buffer
	badW := multipart.NewWriter(&badBody)
	fwBad, _ := badW.CreateFormFile("file", "fake.mp4")
	_, _ = fwBad.Write([]byte("not a real video file at all"))
	_ = badW.Close()
	reqBad := httptest.NewRequest("POST", "/api/admin/videos/upload", &badBody)
	reqBad.Header.Set("Content-Type", badW.FormDataContentType())
	reqBad.Header.Set("Authorization", "Bearer "+adminJWT)
	respBad, err := fiberApp.Test(reqBad, 5000)
	if err != nil {
		t.Fatalf("bad video test err: %v", err)
	}
	if respBad.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid video file, got %d", respBad.StatusCode)
	}

	// 2. Upload valid MP4 header (ISO BMFF ftypisom)
	var mp4Body bytes.Buffer
	mp4W := multipart.NewWriter(&mp4Body)
	_ = mp4W.WriteField("title", "Video Grand Launching")
	_ = mp4W.WriteField("duration_sec", "33.5")
	fwGood, _ := mp4W.CreateFormFile("file", "Video_Grand_Launching_ELOK_XPANSION.mp4")
	fakeMP4 := []byte{
		0x00, 0x00, 0x00, 0x18, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm',
		0x00, 0x00, 0x02, 0x00, 'i', 's', 'o', 'm', 'm', 'p', '4', '1',
		0x00, 0x00, 0x00, 0x08, 'f', 'r', 'e', 'e',
	}
	_, _ = fwGood.Write(fakeMP4)
	_ = mp4W.Close()
	reqGood := httptest.NewRequest("POST", "/api/admin/videos/upload", &mp4Body)
	reqGood.Header.Set("Content-Type", mp4W.FormDataContentType())
	reqGood.Header.Set("Authorization", "Bearer "+adminJWT)
	respGood, err := fiberApp.Test(reqGood, 5000)
	if err != nil || respGood.StatusCode != http.StatusOK {
		t.Fatalf("valid video upload failed: err=%v status=%d", err, respGood.StatusCode)
	}
	var upOut map[string]interface{}
	_ = json.NewDecoder(respGood.Body).Decode(&upOut)
	vidData := upOut["data"].(map[string]interface{})
	vidID := int64(vidData["id"].(float64))
	vidURL := vidData["file_url"].(string)
	if vidID <= 0 || !strings.HasPrefix(vidURL, "/uploads/videos/vid_") {
		t.Fatalf("unexpected uploaded video payload: %v", vidData)
	}

	// 3. List videos
	code, listResp := doJSONReq(t, fiberApp, "GET", "/api/admin/videos", adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("list videos status=%d", code)
	}
	list := listResp["data"].([]interface{})
	if len(list) != 1 {
		t.Fatalf("expected 1 video in list, got %d", len(list))
	}

	// 4. Switch stage P1 to VIDEO mode and start playback
	code, ctrlResp := doJSONReq(t, fiberApp, "POST", "/api/admin/stage/control", adminJWT, map[string]interface{}{
		"screen_id":          1,
		"mode":               "VIDEO",
		"video_id":           vidID,
		"video_url":          vidURL,
		"video_title":        "Video Grand Launching",
		"video_status":       "PLAYING",
		"video_position_sec": 0,
		"video_loop":         false,
		"video_muted":        false,
		"video_end_action":   "WELCOME",
	})
	if code != http.StatusOK {
		t.Fatalf("stage control VIDEO status=%d resp=%v", code, ctrlResp)
	}

	code, stResp := doJSONReq(t, fiberApp, "GET", "/api/public/stage?screen=1", "", nil)
	if code != http.StatusOK {
		t.Fatalf("public stage status=%d", code)
	}
	st := stResp["data"].(map[string]interface{})["stage"].(map[string]interface{})
	if st["mode"] != "VIDEO" || st["video_url"] != vidURL || st["video_status"] != "PLAYING" || st["video_end_action"] != "WELCOME" {
		t.Fatalf("unexpected stage video state: %v", st)
	}
	if int64(st["video_command_seq"].(float64)) < 1 {
		t.Fatalf("expected video_command_seq >= 1, got %v", st["video_command_seq"])
	}

	// 5. Delete video
	code, _ = doJSONReq(t, fiberApp, "DELETE", fmt.Sprintf("/api/admin/videos/%d", vidID), adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("delete video status=%d", code)
	}
	code, listAfter := doJSONReq(t, fiberApp, "GET", "/api/admin/videos", adminJWT, nil)
	if code != http.StatusOK || len(listAfter["data"].([]interface{})) != 0 {
		t.Fatalf("expected 0 videos after delete, got %v", listAfter)
	}
}

func TestWebPushVAPIDSubscriberAndDelivery(t *testing.T) {
	fiberApp, cleanup := setupTestApp(t)
	defer cleanup()

	var gotAuthHeader, gotTTL, gotUrgency string
	mockPushSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuthHeader = r.Header.Get("Authorization")
		gotTTL = r.Header.Get("TTL")
		gotUrgency = r.Header.Get("Urgency")
		w.WriteHeader(http.StatusCreated)
	}))
	defer mockPushSrv.Close()

	// Generate valid P-256 client key + 16-byte auth secret for RFC 8291 encryption
	privKey, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate p256 key: %v", err)
	}
	authSecret := make([]byte, 16)
	_, _ = rand.Read(authSecret)
	p256dhB64 := base64.RawURLEncoding.EncodeToString(privKey.PublicKey().Bytes())
	authB64 := base64.RawURLEncoding.EncodeToString(authSecret)

	code, subResp := doJSONReq(t, fiberApp, "POST", "/api/public/push/subscribe", "", map[string]interface{}{
		"endpoint": mockPushSrv.URL + "/push/test-device",
		"keys": map[string]string{
			"p256dh": p256dhB64,
			"auth":   authB64,
		},
	})
	if code != http.StatusOK {
		t.Fatalf("subscribe push status=%d resp=%v", code, subResp)
	}

	code, loginResp := doJSONReq(t, fiberApp, "POST", "/api/admin/login", "", map[string]string{
		"passcode": "ELOK2027",
	})
	if code != http.StatusOK {
		t.Fatalf("admin login status=%d", code)
	}
	adminJWT := loginResp["data"].(map[string]interface{})["token"].(string)

	code, sendResp := doJSONReq(t, fiberApp, "POST", "/api/admin/push/send", adminJWT, map[string]interface{}{
		"title":       "Tes Lock Screen",
		"body":        "Masuk walau Chrome ditutup",
		"target_type": "ALL",
		"urgent":      true,
	})
	if code != http.StatusOK {
		t.Fatalf("admin send push status=%d resp=%v", code, sendResp)
	}
	data := sendResp["data"].(map[string]interface{})
	if int(data["delivered"].(float64)) != 1 || int(data["failed"].(float64)) != 0 {
		t.Fatalf("expected 1 delivered / 0 failed, got %v", data)
	}
	if gotTTL != "86400" {
		t.Fatalf("expected TTL=86400, got %q", gotTTL)
	}
	if strings.ToLower(gotUrgency) != "high" {
		t.Fatalf("expected Urgency=high, got %q", gotUrgency)
	}

	// Verify VAPID JWT sub claim has single mailto: (not mailto:mailto:)
	tPrefix := "vapid t="
	idx := strings.Index(gotAuthHeader, tPrefix)
	if idx < 0 {
		t.Fatalf("missing vapid token in Authorization header: %q", gotAuthHeader)
	}
	rest := gotAuthHeader[idx+len(tPrefix):]
	if comma := strings.Index(rest, ","); comma > 0 {
		rest = rest[:comma]
	}
	parts := strings.Split(rest, ".")
	if len(parts) != 3 {
		t.Fatalf("invalid VAPID JWT format: %q", rest)
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("decode VAPID JWT payload: %v", err)
	}
	var claims map[string]interface{}
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		t.Fatalf("unmarshal VAPID JWT payload: %v", err)
	}
	if claims["sub"] != "mailto:panitia@elokprinting.com" {
		t.Fatalf("invalid VAPID sub claim: got %v, want mailto:panitia@elokprinting.com", claims["sub"])
	}
}
