package app

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func testAdminLogin(t *testing.T, fiberApp *fiber.App) string {
	t.Helper()
	code, resp := doJSONReq(t, fiberApp, "POST", "/api/admin/login", "", map[string]string{"passcode": "ELOK2027"})
	if code != http.StatusOK {
		t.Fatalf("admin login status=%d", code)
	}
	return resp["data"].(map[string]interface{})["token"].(string)
}

// testCheckinCode returns the code currently shown on the committee QR screen.
func testCheckinCode(t *testing.T, fiberApp *fiber.App) string {
	t.Helper()
	return testCheckinCodeWithJWT(t, fiberApp, testAdminLogin(t, fiberApp))
}

func testCheckinCodeWithJWT(t *testing.T, fiberApp *fiber.App, adminJWT string) string {
	t.Helper()
	code, resp := doJSONReq(t, fiberApp, "GET", "/api/admin/checkin-qr", adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("get checkin qr status=%d", code)
	}
	return resp["data"].(map[string]interface{})["code"].(string)
}

func lookupFirstID(t *testing.T, fiberApp *fiber.App, q string) (int64, map[string]interface{}) {
	t.Helper()
	code, resp := doJSONReq(t, fiberApp, "GET", "/api/public/participants/lookup?q="+q, "", nil)
	if code != http.StatusOK {
		t.Fatalf("lookup %s status=%d", q, code)
	}
	items := resp["data"].([]interface{})
	if len(items) == 0 {
		t.Fatalf("lookup %s returned nothing", q)
	}
	it := items[0].(map[string]interface{})
	return int64(it["id"].(float64)), it
}

func uploadInstanPNG(t *testing.T, fiberApp *fiber.App, qrToken string) int64 {
	t.Helper()
	var pngBuf bytes.Buffer
	_ = png.Encode(&pngBuf, image.NewRGBA(image.Rect(0, 0, 4, 4)))

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("qr_token", qrToken)
	fw, _ := mw.CreateFormFile("photo", "snap.png")
	_, _ = fw.Write(pngBuf.Bytes())
	_ = mw.Close()

	req := httptest.NewRequest("POST", "/api/public/photos/instan", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := fiberApp.Test(req, -1)
	if err != nil {
		t.Fatalf("instan upload: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("instan upload status=%d body=%s", resp.StatusCode, raw)
	}
	var id int64
	if _, err := fmt.Sscanf(string(raw[strings.Index(string(raw), `"id":`)+5:]), "%d", &id); err != nil || id == 0 {
		t.Fatalf("could not read uploaded photo id from %s", raw)
	}
	return id
}

func photoIDs(t *testing.T, fiberApp *fiber.App, url, bearer string) map[int64]bool {
	t.Helper()
	code, resp := doJSONReq(t, fiberApp, "GET", url, bearer, nil)
	if code != http.StatusOK {
		t.Fatalf("GET %s status=%d", url, code)
	}
	out := map[int64]bool{}
	for _, raw := range resp["data"].([]interface{}) {
		out[int64(raw.(map[string]interface{})["id"].(float64))] = true
	}
	return out
}

func TestDynamicCheckinQRAndDeviceLock(t *testing.T) {
	fiberApp, cleanup := setupTestApp(t)
	defer cleanup()

	adminJWT := testAdminLogin(t, fiberApp)
	qrCode := testCheckinCodeWithJWT(t, fiberApp, adminJWT)
	yusufID, _ := lookupFirstID(t, fiberApp, "Yusuf")

	// The QR screen is committee-only.
	if code, _ := doJSONReq(t, fiberApp, "GET", "/api/admin/checkin-qr", "", nil); code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauth checkin-qr, got %d", code)
	}

	// No code / wrong code: attendance refused.
	for _, bad := range []string{"", "AAAAAAAAAA", "short"} {
		code, _ := doJSONReq(t, fiberApp, "POST", "/api/public/checkin/self", "", map[string]interface{}{
			"participant_id": yusufID,
			"checkin_code":   bad,
		})
		if code != http.StatusForbidden {
			t.Fatalf("expected 403 for checkin code %q, got %d", bad, code)
		}
	}
	code, st := doJSONReq(t, fiberApp, "GET", "/api/public/checkin/code?k=WRONGCODE1", "", nil)
	if code != http.StatusOK || st["data"].(map[string]interface{})["valid"] != false {
		t.Fatalf("expected wrong code to be reported invalid, got %d %v", code, st)
	}
	code, st = doJSONReq(t, fiberApp, "GET", "/api/public/checkin/code?k="+strings.ToLower(qrCode), "", nil)
	if code != http.StatusOK || st["data"].(map[string]interface{})["valid"] != true {
		t.Fatalf("expected current code to be valid, got %d %v", code, st)
	}

	// Phone 1 claims Yusuf. A session_code sent by the browser is ignored:
	// the active session (MORNING) is recorded.
	code, resp := doJSONReq(t, fiberApp, "POST", "/api/public/checkin/self", "", map[string]interface{}{
		"participant_id": yusufID,
		"checkin_code":   qrCode,
		"session_code":   "NIGHT",
	})
	if code != http.StatusOK {
		t.Fatalf("first claim status=%d %v", code, resp)
	}
	pass := resp["data"].(map[string]interface{})
	if pass["morning_checked_in"] != true || pass["night_checked_in"] != false {
		t.Fatalf("expected only MORNING recorded, got morning=%v night=%v", pass["morning_checked_in"], pass["night_checked_in"])
	}
	token := pass["qr_token"].(string)

	_, item := lookupFirstID(t, fiberApp, "Yusuf")
	if item["device_bound"] != true {
		t.Fatalf("expected Yusuf to be device_bound in lookup")
	}

	// Night session: another phone still cannot claim the name.
	if code, _ := doJSONReq(t, fiberApp, "PUT", "/api/admin/settings", adminJWT, map[string]string{"active_checkin_session": "NIGHT"}); code != http.StatusOK {
		t.Fatalf("switch to NIGHT status=%d", code)
	}
	code, _ = doJSONReq(t, fiberApp, "POST", "/api/public/checkin/self", "", map[string]interface{}{
		"participant_id": yusufID,
		"checkin_code":   qrCode,
	})
	if code != http.StatusConflict {
		t.Fatalf("expected 409 claiming bound name in NIGHT session, got %d", code)
	}

	// Phone 1 checks in for the night with its token, then again (idempotent).
	for i := 0; i < 2; i++ {
		code, resp = doJSONReq(t, fiberApp, "POST", "/api/public/checkin/self", "", map[string]interface{}{
			"qr_token":     token,
			"checkin_code": qrCode,
		})
		if code != http.StatusOK || resp["data"].(map[string]interface{})["night_checked_in"] != true {
			t.Fatalf("night check-in #%d status=%d %v", i+1, code, resp)
		}
	}

	// Token check-in also needs a valid code.
	code, _ = doJSONReq(t, fiberApp, "POST", "/api/public/checkin/self", "", map[string]interface{}{"qr_token": token})
	if code != http.StatusForbidden {
		t.Fatalf("expected 403 for token check-in without code, got %d", code)
	}

	// "Ganti QR Sekarang": the old code stops working at once.
	code, rot := doJSONReq(t, fiberApp, "POST", "/api/admin/checkin-qr/rotate", adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("rotate status=%d", code)
	}
	newCode := rot["data"].(map[string]interface{})["code"].(string)
	if newCode == qrCode {
		t.Fatalf("rotate returned the same code")
	}
	code, _ = doJSONReq(t, fiberApp, "POST", "/api/public/checkin/self", "", map[string]interface{}{"qr_token": token, "checkin_code": qrCode})
	if code != http.StatusForbidden {
		t.Fatalf("expected 403 for code issued before rotate, got %d", code)
	}
	code, _ = doJSONReq(t, fiberApp, "POST", "/api/public/checkin/self", "", map[string]interface{}{"qr_token": token, "checkin_code": newCode})
	if code != http.StatusOK {
		t.Fatalf("expected new code to work, got %d", code)
	}

	// QR duration setting: default 15, validated, applied.
	if testCheckinQRMinutes(t, fiberApp, adminJWT) != 15 {
		t.Fatalf("expected default QR duration 15 minutes")
	}
	if code, _ := doJSONReq(t, fiberApp, "PUT", "/api/admin/settings", adminJWT, map[string]string{"checkin_qr_rotate_minutes": "2"}); code != http.StatusBadRequest {
		t.Fatalf("expected 400 for 2-minute QR duration, got %d", code)
	}
	if code, _ := doJSONReq(t, fiberApp, "PUT", "/api/admin/settings", adminJWT, map[string]string{"checkin_qr_rotate_minutes": "20"}); code != http.StatusOK {
		t.Fatalf("set QR duration 20 status=%d", code)
	}
	if testCheckinQRMinutes(t, fiberApp, adminJWT) != 20 {
		t.Fatalf("expected QR duration 20 minutes after update")
	}

	// The QR secret never leaves the server.
	for _, ep := range []string{"/api/admin/dashboard", "/api/public/event-info"} {
		req := httptest.NewRequest("GET", ep, nil)
		req.Header.Set("Authorization", "Bearer "+adminJWT)
		r, _ := fiberApp.Test(req, -1)
		raw, _ := io.ReadAll(r.Body)
		r.Body.Close()
		if strings.Contains(string(raw), "system_checkin_qr_secret") {
			t.Fatalf("QR secret leaked in %s", ep)
		}
	}

	// "Pindah Perangkat": old token dies, new token works, name stays locked.
	code, reset := doJSONReq(t, fiberApp, "POST", fmt.Sprintf("/api/admin/participants/%d/reset-device", yusufID), adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("reset-device status=%d", code)
	}
	newToken := reset["data"].(map[string]interface{})["qr_token"].(string)
	if newToken == token || reset["data"].(map[string]interface{})["pass_path"] != "/p/"+newToken {
		t.Fatalf("unexpected reset-device payload %v", reset)
	}
	if code, _ := doJSONReq(t, fiberApp, "GET", "/api/public/pass/"+token, "", nil); code != http.StatusNotFound {
		t.Fatalf("expected old token to be invalid after reset, got %d", code)
	}
	if code, _ := doJSONReq(t, fiberApp, "GET", "/api/public/pass/"+newToken, "", nil); code != http.StatusOK {
		t.Fatalf("expected new token to work after reset, got %d", code)
	}
	code, _ = doJSONReq(t, fiberApp, "POST", "/api/public/checkin/self", "", map[string]interface{}{
		"participant_id": yusufID,
		"checkin_code":   newCode,
	})
	if code != http.StatusConflict {
		t.Fatalf("expected name to stay locked after reset, got %d", code)
	}
	if code, _ := doJSONReq(t, fiberApp, "POST", "/api/admin/participants/999999/reset-device", adminJWT, nil); code != http.StatusNotFound {
		t.Fatalf("expected 404 resetting unknown participant, got %d", code)
	}
}

func testCheckinQRMinutes(t *testing.T, fiberApp *fiber.App, adminJWT string) int {
	t.Helper()
	code, resp := doJSONReq(t, fiberApp, "GET", "/api/admin/checkin-qr", adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("get checkin qr status=%d", code)
	}
	return int(resp["data"].(map[string]interface{})["rotate_minutes"].(float64))
}

func TestOpeningPersonalPassLinkLocksName(t *testing.T) {
	fiberApp, cleanup := setupTestApp(t)
	defer cleanup()

	adminJWT := testAdminLogin(t, fiberApp)
	qrCode := testCheckinCodeWithJWT(t, fiberApp, adminJWT)
	yusufID, _ := lookupFirstID(t, fiberApp, "Yusuf")

	var token string
	_, list := doJSONReq(t, fiberApp, "GET", "/api/admin/participants", adminJWT, nil)
	for _, raw := range list["data"].([]interface{}) {
		pm := raw.(map[string]interface{})
		if int64(pm["id"].(float64)) == yusufID {
			token = pm["qr_token"].(string)
			if pm["device_bound"] != false {
				t.Fatalf("expected Yusuf unbound before opening the pass link")
			}
		}
	}
	if code, _ := doJSONReq(t, fiberApp, "GET", "/api/public/pass/"+token, "", nil); code != http.StatusOK {
		t.Fatalf("open pass link status=%d", code)
	}
	code, _ := doJSONReq(t, fiberApp, "POST", "/api/public/checkin/self", "", map[string]interface{}{
		"participant_id": yusufID,
		"checkin_code":   qrCode,
	})
	if code != http.StatusConflict {
		t.Fatalf("expected 409 claiming a name whose pass link was opened, got %d", code)
	}
}

func TestParticipantPhotoTrashRestoreAndPurge(t *testing.T) {
	fiberApp, cleanup := setupTestApp(t)
	defer cleanup()

	adminJWT := testAdminLogin(t, fiberApp)
	qrCode := testCheckinCodeWithJWT(t, fiberApp, adminJWT)

	claim := func(name string) string {
		id, _ := lookupFirstID(t, fiberApp, name)
		code, resp := doJSONReq(t, fiberApp, "POST", "/api/public/checkin/self", "", map[string]interface{}{
			"participant_id": id,
			"checkin_code":   qrCode,
		})
		if code != http.StatusOK {
			t.Fatalf("claim %s status=%d %v", name, code, resp)
		}
		return resp["data"].(map[string]interface{})["qr_token"].(string)
	}
	yusufToken := claim("Yusuf")
	otherToken := claim("Zidhan")

	photoID := uploadInstanPNG(t, fiberApp, yusufToken)
	trashURL := fmt.Sprintf("/api/public/photos/%d/trash", photoID)

	// Someone else, or no session at all, cannot delete it.
	if code, _ := doJSONReq(t, fiberApp, "POST", trashURL, "", map[string]string{"qr_token": otherToken}); code != http.StatusForbidden {
		t.Fatalf("expected 403 when another participant trashes the photo, got %d", code)
	}
	if code, _ := doJSONReq(t, fiberApp, "POST", trashURL, "", map[string]string{"qr_token": "nope"}); code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid session, got %d", code)
	}
	if !photoIDs(t, fiberApp, "/api/public/photos", "")[photoID] {
		t.Fatalf("photo should still be visible after refused deletes")
	}

	// Owner deletes: gone from gallery, wall, admin list and reactions; kept in Sampah.
	if code, _ := doJSONReq(t, fiberApp, "POST", trashURL, "", map[string]string{"qr_token": yusufToken}); code != http.StatusOK {
		t.Fatalf("owner trash status=%d", code)
	}
	if photoIDs(t, fiberApp, "/api/public/photos", "")[photoID] {
		t.Fatalf("trashed photo still in public gallery")
	}
	if photoIDs(t, fiberApp, "/api/admin/photos", adminJWT)[photoID] {
		t.Fatalf("trashed photo still in admin photo list")
	}
	code, wall := doJSONReq(t, fiberApp, "GET", "/api/public/wall", "", nil)
	if code != http.StatusOK {
		t.Fatalf("wall status=%d", code)
	}
	for _, raw := range wall["data"].(map[string]interface{})["photos"].([]interface{}) {
		if int64(raw.(map[string]interface{})["id"].(float64)) == photoID {
			t.Fatalf("trashed photo still on /wall")
		}
	}
	if code, _ := doJSONReq(t, fiberApp, "POST", fmt.Sprintf("/api/public/photos/%d/react", photoID), "", map[string]string{"qr_token": otherToken, "emoji": "FIRE"}); code != http.StatusNotFound {
		t.Fatalf("expected 404 reacting to a trashed photo, got %d", code)
	}
	if code, _ := doJSONReq(t, fiberApp, "POST", trashURL, "", map[string]string{"qr_token": yusufToken}); code != http.StatusForbidden {
		t.Fatalf("expected trashing twice to be refused, got %d", code)
	}

	code, trash := doJSONReq(t, fiberApp, "GET", "/api/admin/photos/trash", adminJWT, nil)
	if code != http.StatusOK {
		t.Fatalf("trash list status=%d", code)
	}
	found := false
	for _, raw := range trash["data"].([]interface{}) {
		pm := raw.(map[string]interface{})
		if int64(pm["id"].(float64)) == photoID {
			found = true
			if !strings.HasPrefix(pm["deleted_by"].(string), "Peserta: ") || pm["deleted_at"] == "" {
				t.Fatalf("unexpected trash metadata %v", pm)
			}
		}
	}
	if !found {
		t.Fatalf("trashed photo missing from Sampah")
	}

	// Purge only works from Sampah; restore brings it back.
	if code, _ := doJSONReq(t, fiberApp, "POST", fmt.Sprintf("/api/admin/photos/%d/restore", photoID), adminJWT, nil); code != http.StatusOK {
		t.Fatalf("restore status=%d", code)
	}
	if !photoIDs(t, fiberApp, "/api/public/photos", "")[photoID] {
		t.Fatalf("restored photo not back in gallery")
	}
	if code, _ := doJSONReq(t, fiberApp, "DELETE", fmt.Sprintf("/api/admin/photos/%d/permanent", photoID), adminJWT, nil); code != http.StatusNotFound {
		t.Fatalf("expected 404 purging a photo not in Sampah, got %d", code)
	}

	// Admin delete also goes to Sampah first, then permanent delete removes it.
	if code, _ := doJSONReq(t, fiberApp, "DELETE", fmt.Sprintf("/api/admin/photos/%d", photoID), adminJWT, nil); code != http.StatusOK {
		t.Fatalf("admin trash status=%d", code)
	}
	if !photoIDs(t, fiberApp, "/api/admin/photos/trash", adminJWT)[photoID] {
		t.Fatalf("admin-deleted photo should be in Sampah")
	}
	if code, _ := doJSONReq(t, fiberApp, "DELETE", fmt.Sprintf("/api/admin/photos/%d/permanent", photoID), adminJWT, nil); code != http.StatusOK {
		t.Fatalf("purge status=%d", code)
	}
	if photoIDs(t, fiberApp, "/api/admin/photos/trash", adminJWT)[photoID] {
		t.Fatalf("purged photo still in Sampah")
	}
}
