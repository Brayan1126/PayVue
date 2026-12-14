package api_test

// Pruebas de integración: levantan la API real (handlers + servicios +
// repositorios + SQLite en una carpeta temporal) y la recorren por HTTP.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/payvue/payvue-backend/internal/config"
	"github.com/payvue/payvue-backend/internal/container"
)

type client struct {
	t     *testing.T
	base  string
	token string
}

// uploadDirs recuerda la carpeta de recibos de cada servidor de prueba.
var uploadDirs = map[*httptest.Server]string{}

func uploadDirOf(t *testing.T, srv *httptest.Server) string {
	t.Helper()
	return uploadDirs[srv]
}

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	dir := t.TempDir()
	c, err := container.New(config.Config{
		DatabasePath:   filepath.Join(dir, "test.db"),
		UploadDir:      filepath.Join(dir, "uploads"),
		JWTSecret:      "secreto-de-prueba",
		TokenTTL:       time.Hour,
		AllowedOrigins: []string{"*"},
	})
	if err != nil {
		t.Fatalf("container.New: %v", err)
	}
	srv := httptest.NewServer(c.Handler.Router([]string{"*"}))
	uploadDirs[srv] = filepath.Join(dir, "uploads")
	t.Cleanup(func() { srv.Close(); c.Close(); delete(uploadDirs, srv) })
	return srv
}

func (c *client) do(method, path string, body io.Reader, contentType string) (int, map[string]interface{}, []interface{}) {
	c.t.Helper()
	req, _ := http.NewRequest(method, c.base+path, body)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)

	var obj map[string]interface{}
	var arr []interface{}
	if json.Unmarshal(raw, &obj) != nil {
		_ = json.Unmarshal(raw, &arr)
	}
	return resp.StatusCode, obj, arr
}

func (c *client) json(method, path string, payload interface{}) (int, map[string]interface{}, []interface{}) {
	var body io.Reader
	if payload != nil {
		b, _ := json.Marshal(payload)
		body = bytes.NewReader(b)
	}
	return c.do(method, path, body, "application/json")
}

// signUp registra y autentica un usuario nuevo; devuelve un cliente con su token.
func signUp(t *testing.T, srv *httptest.Server, email string) *client {
	t.Helper()
	c := &client{t: t, base: srv.URL}
	creds := map[string]string{"email": email, "password": "secreto123"}
	if status, body, _ := c.json("POST", "/auth/register", creds); status != http.StatusCreated {
		t.Fatalf("register: %d %v", status, body)
	}
	status, body, _ := c.json("POST", "/auth/login", creds)
	if status != http.StatusOK || body["token"] == "" {
		t.Fatalf("login: %d %v", status, body)
	}
	c.token = body["token"].(string)
	return c
}

func createDebt(t *testing.T, c *client, remaining float64) int {
	t.Helper()
	status, body, _ := c.json("POST", "/finances/debt", map[string]interface{}{
		"name": "Tarjeta Visa", "total_amount": 2400000, "remaining_amount": remaining,
		"due_date": "2027-05-15", "interest_rate": 2.1, "num_installments": 12,
		"installment_amount": 200000, "payment_day": 15,
	})
	if status != http.StatusCreated {
		t.Fatalf("crear deuda: %d %v", status, body)
	}
	return int(body["id"].(float64))
}

func pay(t *testing.T, c *client, debtID int, amount string, receipt []byte) (int, map[string]interface{}) {
	t.Helper()
	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	_ = w.WriteField("amount", amount)
	_ = w.WriteField("debt_id", fmt.Sprint(debtID))
	_ = w.WriteField("date", "2026-11-07")
	if receipt != nil {
		part, _ := w.CreateFormFile("receipt", "recibo.png")
		_, _ = part.Write(receipt)
	}
	_ = w.Close()
	status, obj, _ := c.do("POST", "/finances/payment", body, w.FormDataContentType())
	return status, obj
}

func TestIT01_HealthCheck(t *testing.T) {
	srv := newServer(t)
	resp, err := http.Get(srv.URL + "/health")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("health: %v %v", resp, err)
	}
}

func TestIT02_RegisterLoginFlow(t *testing.T) {
	srv := newServer(t)
	c := signUp(t, srv, "ana@mail.com")
	if c.token == "" {
		t.Fatal("el login no devolvió token")
	}

	anon := &client{t: t, base: srv.URL}
	if status, _, _ := anon.json("POST", "/auth/register", map[string]string{"email": "ana@mail.com", "password": "secreto123"}); status != http.StatusConflict {
		t.Errorf("registro duplicado: status %d, se esperaba 409", status)
	}
	if status, _, _ := anon.json("POST", "/auth/login", map[string]string{"email": "ana@mail.com", "password": "mala"}); status != http.StatusUnauthorized {
		t.Errorf("login con contraseña errónea: status %d, se esperaba 401", status)
	}
	if status, _, _ := anon.json("POST", "/auth/register", map[string]string{"email": "no-es-email", "password": "secreto123"}); status != http.StatusBadRequest {
		t.Errorf("registro con email inválido: status %d, se esperaba 400", status)
	}
}

func TestIT03_FinanceRoutesRequireValidToken(t *testing.T) {
	srv := newServer(t)
	for _, token := range []string{"", "token-falso"} {
		c := &client{t: t, base: srv.URL, token: token}
		for _, path := range []string{"/finances/income", "/finances/debt", "/finances/payment"} {
			if status, _, _ := c.json("GET", path, nil); status != http.StatusUnauthorized {
				t.Errorf("GET %s con token %q: status %d, se esperaba 401", path, token, status)
			}
		}
	}
}

func TestIT04_IncomeCRUD(t *testing.T) {
	c := signUp(t, newServer(t), "ana@mail.com")

	status, created, _ := c.json("POST", "/finances/income", map[string]interface{}{"amount": 3500000, "source": "Salario", "date": "2026-11-01"})
	if status != http.StatusCreated {
		t.Fatalf("crear: %d %v", status, created)
	}
	id := int(created["id"].(float64))

	if status, _, list := c.json("GET", "/finances/income", nil); status != http.StatusOK || len(list) != 1 {
		t.Errorf("listar: %d, %d elementos", status, len(list))
	}
	status, updated, _ := c.json("PUT", fmt.Sprintf("/finances/income/%d", id), map[string]interface{}{"amount": 4000000, "source": "Salario", "date": "2026-11-01"})
	if status != http.StatusOK || updated["amount"].(float64) != 4000000 {
		t.Errorf("actualizar: %d %v", status, updated)
	}
	if status, _, _ := c.json("POST", "/finances/income", map[string]interface{}{"amount": -5, "source": "X", "date": "2026-11-01"}); status != http.StatusBadRequest {
		t.Errorf("monto negativo: status %d, se esperaba 400", status)
	}
	if status, _, _ := c.json("DELETE", fmt.Sprintf("/finances/income/%d", id), nil); status != http.StatusOK {
		t.Errorf("eliminar: %d", status)
	}
}

func TestIT05_PaymentUpdatesDebtBalanceAndReceiptIsProtected(t *testing.T) {
	srv := newServer(t)
	ana := signUp(t, srv, "ana@mail.com")
	debtID := createDebt(t, ana, 1600000)

	status, body := pay(t, ana, debtID, "200000", []byte("\x89PNG fake"))
	if status != http.StatusCreated {
		t.Fatalf("pagar: %d %v", status, body)
	}

	_, d, _ := ana.json("GET", fmt.Sprintf("/finances/debt/%d", debtID), nil)
	if d["remaining_amount"].(float64) != 1400000 || d["remaining_payments"].(float64) != 7 {
		t.Errorf("saldo tras el pago: %v", d)
	}

	_, _, payments := ana.json("GET", "/finances/payment", nil)
	if len(payments) != 1 {
		t.Fatalf("se esperaba 1 pago, hay %d", len(payments))
	}
	receiptURL := payments[0].(map[string]interface{})["receipt_url"].(string)

	// El dueño puede ver su recibo usando ?token= (como lo hace <img src>).
	resp, _ := http.Get(srv.URL + receiptURL + "?token=" + ana.token)
	if resp.StatusCode != http.StatusOK {
		t.Errorf("recibo del dueño: status %d", resp.StatusCode)
	}
	// Sin token: 401. Otro usuario: 404.
	if resp, _ := http.Get(srv.URL + receiptURL); resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("recibo sin token: status %d, se esperaba 401", resp.StatusCode)
	}
	beto := signUp(t, srv, "beto@mail.com")
	if resp, _ := http.Get(srv.URL + receiptURL + "?token=" + beto.token); resp.StatusCode != http.StatusNotFound {
		t.Errorf("recibo de otro usuario: status %d, se esperaba 404", resp.StatusCode)
	}
}

func TestIT06_UsersCannotSeeOrTouchEachOthersData(t *testing.T) {
	srv := newServer(t)
	ana := signUp(t, srv, "ana@mail.com")
	beto := signUp(t, srv, "beto@mail.com")
	debtID := createDebt(t, ana, 1600000)
	path := fmt.Sprintf("/finances/debt/%d", debtID)

	if _, _, list := beto.json("GET", "/finances/debt", nil); len(list) != 0 {
		t.Errorf("Beto ve %d deudas de Ana", len(list))
	}
	if status, _, _ := beto.json("GET", path, nil); status != http.StatusNotFound {
		t.Errorf("Beto lee la deuda de Ana: status %d", status)
	}
	if status, _, _ := beto.json("DELETE", path, nil); status != http.StatusNotFound {
		t.Errorf("Beto borra la deuda de Ana: status %d", status)
	}
	if status, _ := pay(t, beto, debtID, "100", []byte("\x89PNG")); status != http.StatusNotFound {
		t.Errorf("Beto paga la deuda de Ana: status %d", status)
	}
	// El recibo del pago rechazado no debe quedar guardado.
	if files, _ := filepath.Glob(filepath.Join(uploadDirOf(t, srv), "*")); len(files) != 0 {
		t.Errorf("quedaron %d recibos huérfanos: %v", len(files), files)
	}
	if status, _, _ := ana.json("GET", path, nil); status != http.StatusOK {
		t.Errorf("la deuda de Ana debe seguir existiendo: status %d", status)
	}
}

func TestIT07_DeletingPaymentRestoresDebtBalance(t *testing.T) {
	ana := signUp(t, newServer(t), "ana@mail.com")
	debtID := createDebt(t, ana, 1600000)
	_, body := pay(t, ana, debtID, "200000", nil)
	paymentID := int(body["id"].(float64))

	if status, _, _ := ana.json("DELETE", fmt.Sprintf("/finances/payment/%d", paymentID), nil); status != http.StatusOK {
		t.Fatalf("eliminar pago: %d", status)
	}
	_, d, _ := ana.json("GET", fmt.Sprintf("/finances/debt/%d", debtID), nil)
	if d["remaining_amount"].(float64) != 1600000 {
		t.Errorf("el saldo no se restauró: %v", d["remaining_amount"])
	}
}

func TestIT08_PayingFullBalanceMarksDebtPaid(t *testing.T) {
	ana := signUp(t, newServer(t), "ana@mail.com")
	debtID := createDebt(t, ana, 300000)

	if status, body := pay(t, ana, debtID, "500000", nil); status != http.StatusCreated {
		t.Fatalf("pagar: %d %v", status, body)
	}
	_, d, _ := ana.json("GET", fmt.Sprintf("/finances/debt/%d", debtID), nil)
	if d["remaining_amount"].(float64) != 0 || d["paid"] != true {
		t.Errorf("la deuda debía quedar saldada: %v", d)
	}
	if status, _ := pay(t, ana, debtID, "100", nil); status != http.StatusConflict {
		t.Errorf("pagar una deuda saldada: status %d, se esperaba 409", status)
	}
}

func TestIT10_ChangePassword(t *testing.T) {
	srv := newServer(t)
	ana := signUp(t, srv, "ana@mail.com")

	if status, _, _ := ana.json("POST", "/auth/change-password", map[string]string{"current_password": "mala", "new_password": "nuevaClave1"}); status != http.StatusUnauthorized {
		t.Errorf("contraseña actual errónea: status %d, se esperaba 401", status)
	}
	if status, body, _ := ana.json("POST", "/auth/change-password", map[string]string{"current_password": "secreto123", "new_password": "nuevaClave1"}); status != http.StatusOK {
		t.Fatalf("cambio válido: %d %v", status, body)
	}
	anon := &client{t: t, base: srv.URL}
	if status, _, _ := anon.json("POST", "/auth/login", map[string]string{"email": "ana@mail.com", "password": "nuevaClave1"}); status != http.StatusOK {
		t.Errorf("login con la nueva contraseña: status %d", status)
	}
	if status, _, _ := anon.json("POST", "/auth/change-password", map[string]string{"current_password": "x", "new_password": "yyyyyy"}); status != http.StatusUnauthorized {
		t.Errorf("sin token: status %d, se esperaba 401", status)
	}
}

func TestIT09_RejectsInvalidReceiptType(t *testing.T) {
	ana := signUp(t, newServer(t), "ana@mail.com")
	debtID := createDebt(t, ana, 1600000)

	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	_ = w.WriteField("amount", "1000")
	_ = w.WriteField("debt_id", fmt.Sprint(debtID))
	part, _ := w.CreateFormFile("receipt", "script.exe")
	_, _ = part.Write([]byte("MZ"))
	_ = w.Close()

	if status, _, _ := ana.do("POST", "/finances/payment", body, w.FormDataContentType()); status != http.StatusBadRequest {
		t.Errorf("recibo .exe: status %d, se esperaba 400", status)
	}
}
